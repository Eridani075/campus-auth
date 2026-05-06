package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type State int

const (
	StateInit         State = iota // 0
	StateProbing                   // 1
	StateAuthRequired              // 2
	StateAuthenticating            // 3
	StateConnected                 // 4
	StateDisconnected              // 5
	StateError                     // 6
)

var stateNames = [...]string{
	"init",
	"probing",
	"auth_required",
	"authenticating",
	"connected",
	"disconnected",
	"error",
}

func (s State) String() string {
	if int(s) < len(stateNames) {
		return stateNames[s]
	}
	return "unknown"
}

type ProbeResult int

const (
	ProbeConnected ProbeResult = iota
	ProbeRedirect
	ProbeNoNetwork
)

type LogEntry struct {
	Time    time.Time `json:"time"`
	Level   string    `json:"level"`
	Message string    `json:"message"`
}

type LogBuffer struct {
	mu  sync.Mutex
	buf []LogEntry
	cap int
}

func NewLogBuffer(cap int) *LogBuffer {
	return &LogBuffer{cap: cap}
}

func (lb *LogBuffer) Append(level, msg string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.buf = append(lb.buf, LogEntry{Time: time.Now(), Level: level, Message: msg})
	if len(lb.buf) > lb.cap {
		lb.buf = lb.buf[len(lb.buf)-lb.cap:]
	}
}

func (lb *LogBuffer) Entries() []LogEntry {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	out := make([]LogEntry, len(lb.buf))
	copy(out, lb.buf)
	return out
}

type Session struct {
	mu        sync.RWMutex
	state     State
	cfg       *Config
	client    *http.Client
	jar       *CookieJar
	proxy     *Proxy
	stopCh    chan struct{}
	wakeCh    chan struct{}
	logBuf    *LogBuffer
	startAt   time.Time
	lastCheck time.Time
	reauthCh  chan struct{}
}

func NewSession(cfg *Config) *Session {
	jar := NewCookieJar("")
	resolver := NewResolver(cfg.Interface, cfg.DNS)
	client := &http.Client{
		Transport: &http.Transport{
			DialContext: BoundDialContext(cfg.Interface, resolver),
		},
	}
	proxy := NewProxy(cfg, jar)
	return &Session{
		state:    StateInit,
		cfg:      cfg,
		client:   client,
		jar:      jar,
		proxy:    proxy,
		stopCh:   make(chan struct{}),
		wakeCh:   make(chan struct{}, 1),
		logBuf:   NewLogBuffer(200),
		startAt:  time.Now(),
		reauthCh: make(chan struct{}, 1),
	}
}

func (s *Session) Run() {
	s.log("info", "session started")
	for {
		select {
		case <-s.stopCh:
			s.log("info", "session stopped")
			return
		default:
			s.tick()
		}
	}
}

func (s *Session) Stop() {
	close(s.stopCh)
}

func (s *Session) sleep(d time.Duration) {
	select {
	case <-s.stopCh:
	case <-s.wakeCh:
	case <-time.After(d):
	}
}

// --- state machine ---

func (s *Session) tick() {
	state := s.getState()
	switch state {
	case StateInit:
		s.log("info", "initializing, starting probe")
		s.setState(StateProbing)

	case StateProbing:
		s.log("info", "probing connectivity...")
		s.lastCheck = time.Now()
		switch s.probeConnectivity() {
		case ProbeConnected:
			s.transition(StateConnected, "connectivity OK")
		case ProbeRedirect:
			s.transition(StateAuthRequired, "captive portal detected")
		default:
			s.transition(StateAuthRequired, "no connectivity, need auth")
		}
		s.sleep(15 * time.Second)

	case StateAuthRequired:
		s.sleep(30 * time.Second)
		s.log("debug", "re-probing while waiting for auth...")
		switch s.probeConnectivity() {
		case ProbeConnected:
			s.transition(StateConnected, "connectivity restored during wait")
		default:
			s.log("debug", "still waiting for authentication")
		}

	case StateConnected:
		interval := time.Duration(s.cfg.KeepaliveInterval) * time.Second
		if interval < 30 {
			interval = 120 * time.Second
		}
		s.sleep(interval)
		s.log("debug", "keepalive check...")
		s.lastCheck = time.Now()
		switch s.probeConnectivity() {
		case ProbeConnected:
			s.log("debug", "keepalive OK")
		default:
			s.transition(StateAuthRequired, "keepalive failed, session may have expired")
		}

	case StateDisconnected:
		s.log("warn", "disconnected, re-trying...")
		s.setState(StateProbing)

	case StateError:
		s.log("error", "error state, restarting...")
		s.sleep(30 * time.Second)
		s.setState(StateInit)
	}
}

func (s *Session) transition(st State, reason string) {
	s.log("info", fmt.Sprintf("%s → %s: %s", s.getState(), st, reason))
	s.setState(st)
}

// --- connectivity detection ---

func (s *Session) probeConnectivity() ProbeResult {
	checkURL := s.cfg.CheckURL
	if checkURL == "" {
		return ProbeConnected
	}
	req, err := http.NewRequest("GET", checkURL, nil)
	if err != nil {
		return ProbeNoNetwork
	}
	req.Header.Set("User-Agent", s.cfg.UserAgent)

	client := &http.Client{
		Transport: s.client.Transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 2 {
				return http.ErrUseLastResponse
			}
			return nil
		},
		Timeout: 10 * time.Second,
	}
	defer client.CloseIdleConnections()

	resp, err := client.Do(req)
	if err != nil {
		return ProbeNoNetwork
	}
	resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusOK:
		return ProbeConnected
	}

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		loc := resp.Header.Get("Location")
		if loc != "" && !strings.Contains(loc, checkURL) {
			return ProbeRedirect
		}
	}
	return ProbeNoNetwork
}

// --- accessors ---

func (s *Session) getState() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *Session) GetState() State {
	return s.getState()
}

func (s *Session) setState(st State) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = st
}

func (s *Session) Uptime() int64 {
	return int64(time.Since(s.startAt).Seconds())
}

func (s *Session) LastCheck() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.lastCheck.IsZero() {
		return ""
	}
	return s.lastCheck.Format("15:04:05")
}

func (s *Session) Logs() []LogEntry {
	return s.logBuf.Entries()
}

func (s *Session) Client() *http.Client {
	return s.client
}

func (s *Session) PortalURL() *url.URL {
	u, _ := url.Parse(s.cfg.PortalURL)
	return u
}

func (s *Session) Proxy() *Proxy {
	return s.proxy
}

func (s *Session) RecreateProxy() {
	s.proxy = NewProxy(s.cfg, s.jar)
}

func (s *Session) log(level, msg string) {
	s.logBuf.Append(level, msg)
}

func (s *Session) UpdateConfig(cfg *Config) {
	s.cfg = cfg
	s.proxy.UpdateConfig(cfg)
}

func (s *Session) ForceRecheck() {
	s.log("info", "manual recheck triggered")
	s.setState(StateProbing)
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}
