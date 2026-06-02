package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type State int

const (
	StateInit          State = iota
	StateProbing
	StateAuthRequired
	StateAuthenticating
	StateConnected
	StateError
)

var stateNames = [...]string{
	"init",
	"probing",
	"auth_required",
	"authenticating",
	"connected",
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
	mu          sync.RWMutex
	state       State
	cfg         *Config
	client      *http.Client
	stopCh      chan struct{}
	wakeCh      chan struct{}
	logBuf      *LogBuffer
	startAt     time.Time
	lastCheck   time.Time
	lastAuthErr string
}

func NewSession(cfg *Config) *Session {
	resolver := NewResolver(cfg.Interface, cfg.DNS)
	client := &http.Client{
		Transport: &http.Transport{
			DialContext: BoundDialContext(cfg.Interface, resolver),
		},
		Timeout: 15 * time.Second,
	}
	return &Session{
		state:   StateInit,
		cfg:     cfg,
		client:  client,
		stopCh:  make(chan struct{}),
		wakeCh:  make(chan struct{}, 1),
		logBuf:  NewLogBuffer(200),
		startAt: time.Now(),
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

func (s *Session) tick() {
	switch s.getState() {
	case StateInit:
		s.log("info", "initializing, starting probe")
		s.setState(StateProbing)

	case StateProbing:
		s.log("info", "probing connectivity...")
		s.lastCheck = time.Now()
		switch s.probeConnectivity() {
		case ProbeConnected:
			s.transition(StateConnected, "already online")
		case ProbeRedirect:
			s.transition(StateAuthRequired, "captive portal detected")
		default:
			s.transition(StateAuthRequired, "no internet, need auth")
			s.sleep(15 * time.Second)
		}

	case StateAuthRequired:
		s.transition(StateAuthenticating, "starting auto-auth")
		s.authenticate()
		s.sleep(2 * time.Second)

	case StateAuthenticating:
		s.log("debug", "waiting for auth to complete...")
		switch s.probeConnectivity() {
		case ProbeConnected:
			s.transition(StateConnected, "auth successful, now online")
		default:
			s.transition(StateAuthRequired, "auth may have failed, retrying")
			s.sleep(10 * time.Second)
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
			s.transition(StateAuthRequired, "session expired, re-authenticating")
		}

	case StateError:
		s.log("error", "error state, restarting in 30s...")
		s.sleep(30 * time.Second)
		s.setState(StateProbing)
	}
}

func (s *Session) authenticate() {
	cfg := s.cfg

	wanIP, err := GetInterfaceIP(cfg.Interface)
	if err != nil {
		s.log("error", "cannot detect WAN IP: "+err.Error())
		s.lastAuthErr = err.Error()
		return
	}

	s.log("info", fmt.Sprintf("authenticating as %s from %s", cfg.UserAccount, wanIP))

	result, err := Authenticate(s.client, cfg.PortalURL, cfg.UserAccount, cfg.UserPassword, wanIP, cfg.UserMAC, cfg.UserAgent)
	if err != nil {
		s.log("error", "auth request failed: "+err.Error())
		s.lastAuthErr = err.Error()
		return
	}

	if result.Success() {
		s.log("info", "auth succeeded: "+result.Message)
		s.lastAuthErr = ""
	} else {
		msg := fmt.Sprintf("auth rejected (result=%d): %s", result.Result, result.Message)
		s.log("error", msg)
		s.lastAuthErr = msg
	}
}

func (s *Session) transition(st State, reason string) {
	s.log("info", fmt.Sprintf("%s → %s: %s", s.getState(), st, reason))
	s.setState(st)
}

func isCaptivePortal(statusCode int, body, checkURL, portalURL string) bool {
	// 1. If it's a 204 check URL but returned 200, it's hijacked
	if strings.Contains(checkURL, "generate_204") && statusCode == http.StatusOK {
		return true
	}

	// 2. If body contains standard HTML tags of a login portal
	lowerBody := strings.ToLower(body)
	if strings.Contains(lowerBody, "<html") ||
		strings.Contains(lowerBody, "<title") ||
		strings.Contains(lowerBody, "eportal") ||
		strings.Contains(lowerBody, "portal") {
		return true
	}

	// 3. If it contains the portal URL's host or domain
	host := portalURL
	if idx := strings.Index(host, "://"); idx != -1 {
		host = host[idx+3:]
	}
	if idx := strings.Index(host, "/"); idx != -1 {
		host = host[:idx]
	}
	if idx := strings.Index(host, ":"); idx != -1 {
		host = host[:idx]
	}
	if host != "" && strings.Contains(lowerBody, strings.ToLower(host)) {
		return true
	}

	return false
}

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
	resp, err := client.Do(req)
	if err != nil {
		return ProbeNoNetwork
	}
	defer resp.Body.Close()

	// Read a small snippet of the body to inspect for hijacking
	buf := make([]byte, 1024)
	n, _ := io.ReadAtLeast(resp.Body, buf, 0)
	bodyStr := string(buf[:n])

	// Drain the remaining body to allow connection reuse
	io.Copy(io.Discard, resp.Body)

	// Detect captive portal hijack
	if isCaptivePortal(resp.StatusCode, bodyStr, checkURL, s.cfg.PortalURL) {
		return ProbeRedirect
	}

	if resp.StatusCode == http.StatusNoContent {
		return ProbeConnected
	}

	if resp.StatusCode == http.StatusOK {
		return ProbeConnected
	}

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		loc := resp.Header.Get("Location")
		if loc != "" {
			return ProbeRedirect
		}
	}
	return ProbeNoNetwork
}

func (s *Session) ForceAuth() {
	s.log("info", "manual auth triggered")
	s.lastAuthErr = ""
	s.authenticate()
	if s.getState() != StateConnected {
		s.setState(StateProbing)
		select {
		case s.wakeCh <- struct{}{}:
		default:
		}
	}
}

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

func (s *Session) LastAuthError() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastAuthErr
}

func (s *Session) log(level, msg string) {
	s.logBuf.Append(level, msg)
	log.Printf("[%s] %s", strings.ToUpper(level), msg)
}

func (s *Session) UpdateConfig(cfg *Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = cfg
	resolver := NewResolver(cfg.Interface, cfg.DNS)
	s.client.Transport = &http.Transport{
		DialContext: BoundDialContext(cfg.Interface, resolver),
	}
}
