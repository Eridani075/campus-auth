package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
)

//go:embed web/static/*
var staticFiles embed.FS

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
	subFS, err := fs.Sub(staticFiles, "web/static")
	if err != nil {
		log.Fatalf("static files: %v", err)
	}
	fileServer := http.FileServer(http.FS(subFS))

	s.mux.Handle("/static/", fileServer)
	s.mux.HandleFunc("/{$}", s.serveIndex)
	s.mux.HandleFunc("/settings", s.serveSettings)
	s.mux.HandleFunc("/logs", s.serveLogs)

	s.mux.HandleFunc("GET /api/status", s.apiStatus)
	s.mux.HandleFunc("GET /api/logs", s.apiLogs)
	s.mux.HandleFunc("GET /api/interfaces", s.apiInterfaces)
	s.mux.HandleFunc("GET /api/config", s.apiGetConfig)
	s.mux.HandleFunc("POST /api/config", s.apiSaveConfig)
	s.mux.HandleFunc("POST /api/reconnect", s.apiReconnect)

	s.mux.Handle("/proxy/", http.HandlerFunc(s.proxyHandler))
	s.mux.HandleFunc("/proxy", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/proxy/", http.StatusMovedPermanently)
	})

	s.mux.HandleFunc("/", s.catchAllProxy)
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
	http.ServeFileFS(w, r, staticFiles, "web/static/index.html")
}

func (s *Server) serveSettings(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, staticFiles, "web/static/settings.html")
}

func (s *Server) serveLogs(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, staticFiles, "web/static/logs.html")
}

// --- API handlers ---

func (s *Server) apiStatus(w http.ResponseWriter, r *http.Request) {
	resp := map[string]interface{}{
		"state":      s.session.GetState().String(),
		"interface":  s.config.Interface,
		"port":       s.config.Port,
		"portal_url": s.config.PortalURL,
		"check_url":  s.config.CheckURL,
		"uptime":     s.session.Uptime(),
		"last_check": s.session.LastCheck(),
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
		"portal_host":        s.config.PortalHost,
		"dns":                s.config.DNS,
		"check_url":          s.config.CheckURL,
		"keepalive_url":      s.config.KeepaliveURL,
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
	s.config.PortalHost = incoming.PortalHost
	s.config.DNS = incoming.DNS
	if incoming.CheckURL != "" {
		s.config.CheckURL = incoming.CheckURL
	}
	s.config.KeepaliveURL = incoming.KeepaliveURL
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

func (s *Server) apiReconnect(w http.ResponseWriter, r *http.Request) {
	s.session.ForceRecheck()
	writeJSON(w, http.StatusOK, map[string]string{"status": "reconnecting"})
}

// --- proxy handler ---

func (s *Server) proxyHandler(w http.ResponseWriter, r *http.Request) {
	px := s.session.Proxy()
	if px == nil {
		http.Error(w, "proxy not ready", http.StatusServiceUnavailable)
		return
	}
	px.ServeHTTP(w, r)
}

func (s *Server) catchAllProxy(w http.ResponseWriter, r *http.Request) {
	px := s.session.Proxy()
	if px == nil {
		http.Error(w, "proxy not ready", http.StatusServiceUnavailable)
		return
	}
	px.ServeHTTPCatchAll(w, r)
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
