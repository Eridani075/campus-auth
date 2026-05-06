package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

type cookieRecord struct {
	URL     string       `json:"url"`
	Cookies []*httpCookie `json:"cookies"`
}

type httpCookie struct {
	Name       string    `json:"name"`
	Value      string    `json:"value"`
	Path       string    `json:"path"`
	Domain     string    `json:"domain"`
	Expires    time.Time `json:"expires"`
	RawExpires string    `json:"raw_expires"`
	MaxAge     int       `json:"max_age"`
	Secure     bool      `json:"secure"`
	HttpOnly   bool      `json:"http_only"`
	SameSite   int       `json:"same_site"`
	Raw        string    `json:"raw"`
	Unparsed   []string  `json:"unparsed"`
}

type CookieJar struct {
	mu       sync.Mutex
	jar      http.CookieJar
	filePath string
	entries  []cookieRecord
}

func NewCookieJar(filePath string) *CookieJar {
	j, err := cookiejar.New(nil)
	if err != nil {
		log.Fatalf("cookiejar: %v", err)
	}
	c := &CookieJar{
		jar:      j,
		filePath: filePath,
	}
	c.load()
	return c
}

func (c *CookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.jar.SetCookies(u, cookies)
	c.entries = append(c.entries, cookieRecord{
		URL:     u.String(),
		Cookies: toSerializable(cookies),
	})
	c.prune()
	c.save()
}

func (c *CookieJar) Cookies(u *url.URL) []*http.Cookie {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.jar.Cookies(u)
}

func (c *CookieJar) save() {
	if c.filePath == "" {
		return
	}
	data, err := json.Marshal(c.entries)
	if err != nil {
		return
	}
	if idx := strings.LastIndex(c.filePath, "/"); idx > 0 {
		os.MkdirAll(c.filePath[:idx], 0755)
	}
	os.WriteFile(c.filePath, data, 0600)
}


func (c *CookieJar) load() {
	if c.filePath == "" {
		return
	}
	data, err := os.ReadFile(c.filePath)
	if err != nil {
		return
	}
	var records []cookieRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return
	}
	for _, rec := range records {
		u, err := url.Parse(rec.URL)
		if err != nil {
			continue
		}
		cookies := fromSerializable(rec.Cookies)
		if len(cookies) > 0 {
			c.jar.SetCookies(u, cookies)
		}
	}
	c.entries = records
}

func (c *CookieJar) prune() {
	if len(c.entries) > 1000 {
		c.entries = c.entries[len(c.entries)-500:]
	}
}

func toSerializable(cookies []*http.Cookie) []*httpCookie {
	out := make([]*httpCookie, len(cookies))
	for i, c := range cookies {
		out[i] = &httpCookie{
			Name:       c.Name,
			Value:      c.Value,
			Path:       c.Path,
			Domain:     c.Domain,
			Expires:    c.Expires,
			RawExpires: c.RawExpires,
			MaxAge:     c.MaxAge,
			Secure:     c.Secure,
			HttpOnly:   c.HttpOnly,
			Raw:        c.Raw,
			Unparsed:   c.Unparsed,
		}
	}
	return out
}

func fromSerializable(cookies []*httpCookie) []*http.Cookie {
	out := make([]*http.Cookie, len(cookies))
	for i, c := range cookies {
		out[i] = &http.Cookie{
			Name:       c.Name,
			Value:      c.Value,
			Path:       c.Path,
			Domain:     c.Domain,
			Expires:    c.Expires,
			RawExpires: c.RawExpires,
			MaxAge:     c.MaxAge,
			Secure:     c.Secure,
			HttpOnly:   c.HttpOnly,
			Raw:        c.Raw,
			Unparsed:   c.Unparsed,
		}
	}
	return out
}
