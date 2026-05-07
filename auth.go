package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// BuildAuthURL constructs the Dr.COM authentication GET URL.
// The account is auto-prefixed with ",0," if not already present.
func BuildAuthURL(portalURL, account, password, wanIP, mac, ua string) (string, error) {
	base := strings.TrimRight(portalURL, "/")
	account = normalizeAccount(account)

	params := url.Values{}
	params.Set("callback", "dr1004")
	params.Set("login_method", "1")
	params.Set("user_account", account)
	params.Set("user_password", password)
	params.Set("wlan_user_ip", wanIP)
	params.Set("wlan_user_ipv6", "")
	params.Set("wlan_user_mac", mac)
	params.Set("wlan_vlan_id", "0")
	params.Set("wlan_ac_ip", "")
	params.Set("wlan_ac_name", "")
	params.Set("authex_enable", "")
	params.Set("jsVersion", "4.2.2")
	params.Set("terminal_type", "1")
	params.Set("lang", "zh-cn")
	params.Set("v", fmt.Sprintf("%d", time.Now().UnixMilli()))

	return base + "/eportal/portal/login?" + params.Encode(), nil
}

// AuthResult holds the parsed Dr.COM JSONP response.
type AuthResult struct {
	Result  int    `json:"result"`
	Message string `json:"msg"`
}

// Success returns true if authentication succeeded.
func (r *AuthResult) Success() bool {
	return r.Result == 1
}

// ParseJSONP extracts the JSON payload from a Dr.COM JSONP response
// like: dr1004({"result":1,"msg":"Portal协议认证成功！"});
func ParseJSONP(body []byte) (*AuthResult, error) {
	s := strings.TrimSpace(string(body))

	const prefix = "dr1004("
	const suffix = ");"
	const suffixAlt = ")"

	if !strings.HasPrefix(s, prefix) {
		return nil, fmt.Errorf("not a valid JSONP response")
	}

	inner := s[len(prefix):]
	if strings.HasSuffix(inner, suffix) {
		inner = inner[:len(inner)-len(suffix)]
	} else if strings.HasSuffix(inner, suffixAlt) {
		inner = inner[:len(inner)-len(suffixAlt)]
	} else {
		return nil, fmt.Errorf("not a valid JSONP response")
	}

	var result AuthResult
	if err := json.Unmarshal([]byte(inner), &result); err != nil {
		return nil, fmt.Errorf("json decode: %w", err)
	}
	return &result, nil
}

// GetInterfaceIP returns the first non-loopback IPv4 address on the given interface.
func GetInterfaceIP(ifaceName string) (string, error) {
	iface, err := net.InterfaceByName(ifaceName)
	if err != nil {
		return "", fmt.Errorf("interface %s not found: %w", ifaceName, err)
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return "", fmt.Errorf("cannot read addrs: %w", err)
	}
	for _, addr := range addrs {
		ipnet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip4 := ipnet.IP.To4()
		if ip4 != nil && !ip4.IsLoopback() {
			return ip4.String(), nil
		}
	}
	return "", fmt.Errorf("no IPv4 address on interface %s", ifaceName)
}

// Authenticate sends the Dr.COM auth GET request and returns the parsed result.
//
// The client should be configured with SO_BINDTODEVICE via BoundDialContext
// to ensure traffic goes out the correct interface.
func Authenticate(client *http.Client, portalURL, account, password, wanIP, mac, ua string) (*AuthResult, error) {
	authURL, err := BuildAuthURL(portalURL, account, password, wanIP, mac, ua)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("GET", authURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Referer", strings.TrimRight(portalURL, "/")+"/")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("auth request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	return ParseJSONP(body)
}

func normalizeAccount(account string) string {
	if strings.HasPrefix(account, ",0,") {
		return account
	}
	return ",0," + account
}
