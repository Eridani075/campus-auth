package main

import (
	"crypto/tls"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Proxy struct {
	client     *http.Client
	rewriter   *Rewriter
	portalURL  *url.URL
	portalHost string
	resolver   *net.Resolver
	iface      string
}

func NewProxy(cfg *Config, jar *CookieJar) *Proxy {
	resolver := NewResolver(cfg.Interface, cfg.DNS)
	tlsCfg := &tls.Config{
		ServerName:         tlsServerName(cfg),
		InsecureSkipVerify: true,
	}
	transport := &http.Transport{
		DialContext:      BoundDialContext(cfg.Interface, resolver),
		TLSClientConfig:  tlsCfg,
	}
	client := &http.Client{
		Transport: transport,
		Jar:       jar,
		Timeout:   30 * time.Second,
	}
	portalURL, _ := url.Parse(cfg.PortalURL)
	rewriter := NewRewriter(cfg.PortalURL, cfg.PortalHost, "/proxy", "", cfg.Port)
	return &Proxy{
		client:     client,
		rewriter:   rewriter,
		portalURL:  portalURL,
		portalHost: cfg.PortalHost,
		resolver:   resolver,
		iface:      cfg.Interface,
	}
}

func (p *Proxy) UpdateTransport(iface string) {
	p.client.CloseIdleConnections()
	p.resolver = NewResolver(iface, "")
	p.client.Transport = &http.Transport{
		DialContext:     BoundDialContext(iface, p.resolver),
		TLSClientConfig: p.client.Transport.(*http.Transport).TLSClientConfig,
	}
}

func (p *Proxy) UpdateConfig(cfg *Config) {
	p.iface = cfg.Interface
	p.resolver = NewResolver(cfg.Interface, cfg.DNS)
	tlsCfg := &tls.Config{
		ServerName:         tlsServerName(cfg),
		InsecureSkipVerify: true,
	}
	transport := &http.Transport{
		DialContext:     BoundDialContext(cfg.Interface, p.resolver),
		TLSClientConfig: tlsCfg,
	}
	p.client.CloseIdleConnections()
	p.client.Transport = transport
	log.Printf("proxy: transport updated (iface=%s, dns=%s, tls_sni=%s)", cfg.Interface, cfg.DNS, tlsCfg.ServerName)
	portalURL, err := url.Parse(cfg.PortalURL)
	if err == nil {
		p.portalURL = portalURL
	}
	p.portalHost = cfg.PortalHost
	p.rewriter = NewRewriter(cfg.PortalURL, cfg.PortalHost, "/proxy", "", cfg.Port)
}

func tlsServerName(cfg *Config) string {
	if cfg.PortalHost != "" {
		return cfg.PortalHost
	}
	if u, err := url.Parse(cfg.PortalURL); err == nil {
		return u.Hostname()
	}
	return ""
}

func (p *Proxy) hostHeader() string {
	if p.portalHost != "" {
		return p.portalHost
	}
	return p.portalURL.Host
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("proxy: handler /proxy/ path=%s", r.URL.String())
	p.proxyRequest(w, r, true)
}

func (p *Proxy) ServeHTTPCatchAll(w http.ResponseWriter, r *http.Request) {
	log.Printf("proxy: catch-all path=%s", r.URL.String())
	p.proxyRequest(w, r, false)
}

func (p *Proxy) proxyRequest(w http.ResponseWriter, r *http.Request, hasPrefix bool) {
	var path string
	if hasPrefix {
		path = strings.TrimPrefix(r.URL.Path, "/proxy")
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		if path == "/" && r.URL.RawQuery == "" {
			p.servePortalRoot(w, r)
			return
		}
	} else {
		path = r.URL.Path
	}

	backendURL := *p.portalURL
	backendURL.Scheme = p.backendScheme(path)
	backendURL.Host = p.backendHost(path)
	backendURL.Path = path
	backendURL.RawQuery = r.URL.RawQuery

	log.Printf("proxy: backend %s %s", r.Method, backendURL.String())

	outReq, err := http.NewRequestWithContext(r.Context(), r.Method, backendURL.String(), r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	copyHeaders(outReq.Header, r.Header)
	outReq.Header.Del("Proxy-Connection")
	outReq.Header.Del("Proxy-Authorization")
	outReq.Header.Del("TE")
	outReq.Header.Del("Trailer")
	outReq.Header.Del("Transfer-Encoding")
	outReq.Host = p.hostHeader()

	resp, err := p.client.Do(outReq)
	if err != nil {
		http.Error(w, "Bad Gateway: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyHeaders(w.Header(), resp.Header)
	w.Header().Del("Content-Length")

	if loc := w.Header().Get("Location"); loc != "" {
		w.Header().Set("Location", p.rewriter.RewriteLocation(loc))
	}

	w.WriteHeader(resp.StatusCode)

	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "text/html") {
		body, _ := io.ReadAll(resp.Body)
		proxyHost := r.Host
		if h, _, err := net.SplitHostPort(proxyHost); err == nil {
			proxyHost = h
		}
		body = p.rewriter.RewriteBody(body, proxyHost)
		w.Write(body)
		return
	}
	io.Copy(w, resp.Body)
}

func (p *Proxy) backendScheme(path string) string {
	if strings.HasPrefix(path, "/a79.htm") || strings.HasPrefix(path, "/eportal/") {
		return "https"
	}
	return p.portalURL.Scheme
}

func (p *Proxy) backendHost(path string) string {
	host := p.portalURL.Hostname()
	if strings.HasPrefix(path, "/eportal/") || strings.HasPrefix(path, "/eportal?") {
		return host + ":801"
	}
	if strings.HasPrefix(path, "/a79.htm") {
		return host + ":443"
	}
	if p.portalURL.Port() != "" {
		return p.portalURL.Host
	}
	return host + ":80"
}

func (p *Proxy) servePortalRoot(w http.ResponseWriter, r *http.Request) {
	req, _ := http.NewRequestWithContext(r.Context(), "GET", p.portalURL.String(), nil)
	req.Host = p.hostHeader()
	log.Printf("proxy: fetching portal %s (Host: %s, iface: %s)", p.portalURL.String(), req.Host, p.iface)
	resp, err := p.client.Do(req)
	if err != nil {
		log.Printf("proxy: portal fetch error: %v", err)
		http.Error(w, "Cannot reach portal: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	log.Printf("proxy: portal responded %d (type: %s)", resp.StatusCode, resp.Header.Get("Content-Type"))

	copyHeaders(w.Header(), resp.Header)
	w.Header().Del("Content-Length")

	if loc := w.Header().Get("Location"); loc != "" {
		log.Printf("proxy: portal redirect → %s", loc)
		w.Header().Set("Location", p.rewriter.RewriteLocation(loc))
		w.WriteHeader(resp.StatusCode)
		return
	}

	w.WriteHeader(resp.StatusCode)

	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "text/html") {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("proxy: portal HTML (%d bytes)", len(body))
		if len(body) > 0 {
			preview := body
			if len(preview) > 500 {
				preview = preview[:500]
			}
			log.Printf("proxy: portal HTML preview:\n%s", string(preview))
		}
		proxyHost := r.Host
		if h, _, err := net.SplitHostPort(proxyHost); err == nil {
			proxyHost = h
		}
		body = p.rewriter.RewriteBody(body, proxyHost)
		w.Write(body)
		return
	}
	io.Copy(w, resp.Body)
}

func copyHeaders(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}
