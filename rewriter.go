package main

import (
	"bytes"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type Rewriter struct {
	portalHost  string
	proxyPrefix string
	proxyPort   int
}

func NewRewriter(portalURL, portalHost, proxyPrefix, proxyHost string, proxyPort int) *Rewriter {
	u, err := url.Parse(portalURL)
	if err != nil {
		u = &url.URL{Scheme: "https", Host: "portal"}
	}
	host := portalHost
	if host == "" {
		host = u.Host
	}
	if !strings.HasPrefix(proxyPrefix, "/") {
		proxyPrefix = "/" + proxyPrefix
	}
	return &Rewriter{portalHost: host, proxyPrefix: proxyPrefix, proxyPort: proxyPort}
}

func (rw *Rewriter) RewriteBody(body []byte, proxyHost string) []byte {
	body = rw.removeBaseTag(body)
	body = rw.injectBaseTag(body)
	body = rw.rewriteInlineJS(body, proxyHost)
	body = rw.rewriteSchemeHTTP(body)
	body = rw.rewriteAbsoluteURLs(body)
	body = rw.rewriteProtocolRelativeURLs(body)
	body = rw.rewriteCSSUrls(body)
	return body
}

func (rw *Rewriter) RewriteLocation(location string) string {
	if rw.matchesHost(location) {
		return rw.stripHost(location)
	}
	if strings.HasPrefix(location, "/") && !strings.HasPrefix(location, rw.proxyPrefix) {
		return rw.proxyPrefix + location
	}
	return location
}

func (rw *Rewriter) matchesHost(rawURL string) bool {
	return strings.HasPrefix(rawURL, "http://"+rw.portalHost) ||
		strings.HasPrefix(rawURL, "https://"+rw.portalHost) ||
		strings.HasPrefix(rawURL, "//"+rw.portalHost)
}

func (rw *Rewriter) stripHost(rawURL string) string {
	for _, scheme := range []string{"http://", "https://", "//"} {
		prefix := scheme + rw.portalHost
		if strings.HasPrefix(rawURL, prefix) {
			path := rawURL[len(prefix):]
			if path == "" {
				path = "/"
			}
			return rw.proxyPrefix + path
		}
	}
	return rawURL
}

func (rw *Rewriter) removeBaseTag(body []byte) []byte {
	var baseRe = regexp.MustCompile(`(?i)<base[^>]*>`)
	return baseRe.ReplaceAll(body, []byte{})
}

func (rw *Rewriter) injectBaseTag(body []byte) []byte {
	baseTag := []byte(`<head><base href="` + rw.proxyPrefix + `/">`)
	return bytes.Replace(body, []byte(`<head>`), baseTag, 1)
}

var attrPattern = regexp.MustCompile(
	`((?:src|href|action|data|poster)\s*=\s*["'])(https?://[^"']+)(["'])`,
)

func (rw *Rewriter) rewriteAbsoluteURLs(body []byte) []byte {
	return attrPattern.ReplaceAllFunc(body, func(match []byte) []byte {
		parts := attrPattern.FindSubmatch(match)
		if len(parts) < 4 {
			return match
		}
		attr := string(parts[1])
		rawURL := string(parts[2])
		quote := string(parts[3])

		if !rw.matchesHost(rawURL) {
			return match
		}
		return []byte(attr + rw.stripHost(rawURL) + quote)
	})
}

var protoRelativePattern = regexp.MustCompile(
	`((?:src|href|action|data)\s*=\s*["'])//([^"']+)(["'])`,
)

func (rw *Rewriter) rewriteProtocolRelativeURLs(body []byte) []byte {
	return protoRelativePattern.ReplaceAllFunc(body, func(match []byte) []byte {
		parts := protoRelativePattern.FindSubmatch(match)
		if len(parts) < 4 {
			return match
		}
		attr := string(parts[1])
		rest := string(parts[2])
		quote := string(parts[3])

		if !strings.HasPrefix(rest, rw.portalHost) {
			return match
		}
		idx := strings.Index(rest, "/")
		if idx < 0 {
			return match
		}
		return []byte(attr + rw.proxyPrefix + rest[idx:] + quote)
	})
}

var cssUrlPattern = regexp.MustCompile(
	`url\(["']?(https?://[^)"']+|//[^)"']+)["']?\)`,
)

func (rw *Rewriter) rewriteCSSUrls(body []byte) []byte {
	return cssUrlPattern.ReplaceAllFunc(body, func(match []byte) []byte {
		m := cssUrlPattern.FindSubmatch(match)
		if len(m) < 2 {
			return match
		}
		rawURL := string(m[1])
		if !rw.matchesHost(rawURL) {
			return match
		}
		return []byte("url(" + rw.stripHost(rawURL) + ")")
	})
}

var httpsSchemePattern = regexp.MustCompile(`["']https://["'](\s*\+\s*(?:v4serip|v46ip|domain))`)

var inlineJSVars = []struct {
	pattern *regexp.Regexp
	replace func(proxyHost string, proxyPort int) string
}{
	{regexp.MustCompile(`v4serip\s*=\s*['"][^'"]*['"]`), func(h string, p int) string { return "v4serip='" + h + "'" }},
	{regexp.MustCompile(`v46ip\s*=\s*['"][^'"]*['"]`), func(h string, p int) string { return "v46ip='" + h + "'" }},
	{regexp.MustCompile(`v6\s*=\s*['"][^'"]*['"]`), func(h string, p int) string { return "v6=''" }},
	{regexp.MustCompile(`myv6ip\s*=\s*['"][^'"]*['"]`), func(h string, p int) string { return "myv6ip=''" }},
	{regexp.MustCompile(`domain\s*=\s*['"][^'"]*['"]`), func(h string, p int) string { return "domain='" + h + "'" }},
	{regexp.MustCompile(`ss5\s*=\s*['"][^'"]*['"]`), func(h string, p int) string { return "ss5=''" }},
	{regexp.MustCompile(`ss6\s*=\s*['"][^'"]*['"]`), func(h string, p int) string { return "ss6=''" }},
	{regexp.MustCompile(`\bauthloginport\s*=\s*\d+`), func(h string, p int) string { return "authloginport=" + itoa(p) }},
	{regexp.MustCompile(`\bauthlogoutport\s*=\s*\d+`), func(h string, p int) string { return "authlogoutport=" + itoa(p) }},
	{regexp.MustCompile(`\bqueryport\s*=\s*\d+`), func(h string, p int) string { return "queryport=" + itoa(p) }},
}

func (rw *Rewriter) rewriteInlineJS(body []byte, proxyHost string) []byte {
	for _, r := range inlineJSVars {
		before := len(body)
		body = r.pattern.ReplaceAll(body, []byte(r.replace(proxyHost, rw.proxyPort)))
		after := len(body)
		if before != after {
			log.Printf("rewriter: js var matched pattern=%s", r.pattern.String())
		}
	}
	return body
}

func (rw *Rewriter) rewriteSchemeHTTP(body []byte) []byte {
	before := body
	body = httpsSchemePattern.ReplaceAllFunc(body, func(match []byte) []byte {
		log.Printf("rewriter: scheme https→http matched: %s", string(match))
		return bytes.Replace(match, []byte("https://"), []byte("http://"), 1)
	})
	if !bytes.Equal(before, body) {
		log.Printf("rewriter: scheme rewrite applied on HTML (%d bytes)", len(body))
	}
	return body
}

func itoa(n int) string {
	if n <= 0 {
		return "0"
	}
	return strconv.Itoa(n)
}
