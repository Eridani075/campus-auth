package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Server struct {
	httpServer *http.Server
	mux        *http.ServeMux
	config     *Config
	configPath string
	session    *Session
}

func NewServer(cfg *Config, configPath string, sess *Session) (*Server, error) {
	s := &Server{
		mux:        http.NewServeMux(),
		config:     cfg,
		configPath: configPath,
		session:    sess,
	}
	s.registerRoutes()
	return s, nil
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("/{$}", s.serveIndex)
	s.mux.HandleFunc("/settings", s.serveSettings)
	s.mux.HandleFunc("/logs", s.serveLogs)

	s.mux.HandleFunc("GET /api/status", s.apiStatus)
	s.mux.HandleFunc("GET /api/logs", s.apiLogs)
	s.mux.HandleFunc("GET /api/interfaces", s.apiInterfaces)
	s.mux.HandleFunc("GET /api/config", s.apiGetConfig)
	s.mux.HandleFunc("POST /api/config", s.apiSaveConfig)
	s.mux.HandleFunc("POST /api/login", s.apiLogin)
}

func (s *Server) ListenAndServe() error {
	addr := fmt.Sprintf(":%d", s.config.Port)
	s.httpServer = &http.Server{Addr: addr, Handler: s.loggingMiddleware(s.mux)}
	log.Printf("HTTP server listening on %s", addr)
	return s.httpServer.ListenAndServe()
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("http: %s %s (Host: %s, UA: %s)", r.Method, r.URL.String(), r.Host, r.Header.Get("User-Agent"))
		next.ServeHTTP(w, r)
	})
}

func (s *Server) Close() {
	if s.httpServer != nil {
		s.httpServer.Close()
	}
}

// --- page handlers ---

func (s *Server) serveIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(pageIndex))
}

func (s *Server) serveSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(pageSettings))
}

func (s *Server) serveLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(pageLogs))
}

// --- API handlers ---

func (s *Server) apiStatus(w http.ResponseWriter, r *http.Request) {
	wanIP, _ := GetInterfaceIP(s.config.Interface)
	resp := map[string]interface{}{
		"state":          s.session.GetState().String(),
		"interface":      s.config.Interface,
		"port":           s.config.Port,
		"portal_url":     s.config.PortalURL,
		"check_url":      s.config.CheckURL,
		"wan_ip":         wanIP,
		"uptime":         s.session.Uptime(),
		"last_check":     s.session.LastCheck(),
		"last_auth_error": s.session.LastAuthError(),
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) apiLogs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.session.Logs())
}

func (s *Server) apiInterfaces(w http.ResponseWriter, r *http.Request) {
	ifaces, err := ListInterfaces()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, ifaces)
}

func (s *Server) apiGetConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"port":               s.config.Port,
		"interface":          s.config.Interface,
		"portal_url":         s.config.PortalURL,
		"dns":                s.config.DNS,
		"user_account":       s.config.UserAccount,
		"user_password":      s.config.UserPassword,
		"user_mac":           s.config.UserMAC,
		"check_url":          s.config.CheckURL,
		"keepalive_interval": s.config.KeepaliveInterval,
		"user_agent":         s.config.UserAgent,
		"enabled":            s.config.Enabled,
	})
}

func (s *Server) apiSaveConfig(w http.ResponseWriter, r *http.Request) {
	var incoming Config
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if incoming.Port > 0 {
		s.config.Port = incoming.Port
	}
	if incoming.Interface != "" {
		s.config.Interface = incoming.Interface
	}
	if incoming.PortalURL != "" {
		s.config.PortalURL = incoming.PortalURL
	}
	s.config.DNS = incoming.DNS
	s.config.UserAccount = incoming.UserAccount
	s.config.UserPassword = incoming.UserPassword
	s.config.UserMAC = incoming.UserMAC
	if incoming.CheckURL != "" {
		s.config.CheckURL = incoming.CheckURL
	}
	if incoming.KeepaliveInterval > 0 {
		s.config.KeepaliveInterval = incoming.KeepaliveInterval
	}
	if incoming.UserAgent != "" {
		s.config.UserAgent = incoming.UserAgent
	}
	s.session.UpdateConfig(s.config)
	s.session.log("info", "configuration updated")
	if err := SaveConfig(s.configPath, s.config); err != nil {
		s.session.log("error", "failed to save config to disk: "+err.Error())
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
}

func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	s.session.ForceAuth()
	writeJSON(w, http.StatusOK, map[string]string{"status": "authenticating"})
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
