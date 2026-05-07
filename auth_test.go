package main

import (
	"net/http"
	"testing"
)

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestBuildAuthURL(t *testing.T) {
	url, err := BuildAuthURL(
		"http://rz.cqc.edu.cn:801",
		",0,2025041700208",
		"531341",
		"10.6.162.58",
		"000000000000",
		"Mozilla/5.0",
	)
	if err != nil {
		t.Fatalf("BuildAuthURL error: %v", err)
	}

	checks := []string{
		"/eportal/portal/login",
		"callback=dr1004",
		"login_method=1",
		"user_account=%2C0%2C2025041700208",
		"user_password=531341",
		"wlan_user_ip=10.6.162.58",
		"wlan_user_mac=000000000000",
		"wlan_vlan_id=0",
		"jsVersion=4.2.2",
		"terminal_type=1",
		"lang=zh-cn",
	}
	for _, c := range checks {
		if !containsStr(url, c) {
			t.Errorf("URL missing %q:\n%s", c, url)
		}
	}
}

func TestBuildAuthURL_trailingSlash(t *testing.T) {
	url, err := BuildAuthURL(
		"http://rz.cqc.edu.cn:801/",
		",0,2025041700208",
		"pw",
		"1.2.3.4",
		"000000000000",
		"ua",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !containsStr(url, ":801/eportal/portal/login?") {
		t.Errorf("double slash in URL: %s", url)
	}
}

func TestParseJSONP_success(t *testing.T) {
	body := []byte(`dr1004({"result":1,"msg":"Portal协议认证成功！"});`)
	result, err := ParseJSONP(body)
	if err != nil {
		t.Fatalf("ParseJSONP error: %v", err)
	}
	if !result.Success() {
		t.Errorf("expected success (result=1), got result=%d", result.Result)
	}
	if result.Message != "Portal协议认证成功！" {
		t.Errorf("message = %q", result.Message)
	}
}

func TestParseJSONP_failure(t *testing.T) {
	body := []byte(`dr1004({"result":0,"msg":"账号或密码错误"});`)
	result, err := ParseJSONP(body)
	if err != nil {
		t.Fatalf("ParseJSONP error: %v", err)
	}
	if result.Success() {
		t.Errorf("expected failure (result=0), got success")
	}
	if result.Message != "账号或密码错误" {
		t.Errorf("message = %q", result.Message)
	}
}

func TestParseJSONP_noSemicolon(t *testing.T) {
	body := []byte(`dr1004({"result":1,"msg":"ok"})`)
	result, err := ParseJSONP(body)
	if err != nil {
		t.Fatalf("ParseJSONP error: %v", err)
	}
	if !result.Success() {
		t.Error("expected success")
	}
}

func TestParseJSONP_whitespace(t *testing.T) {
	body := []byte(`  dr1004({"result":1,"msg":"ok"})  `)
	result, err := ParseJSONP(body)
	if err != nil {
		t.Fatalf("ParseJSONP error: %v", err)
	}
	if !result.Success() {
		t.Error("expected success")
	}
}

func TestParseJSONP_invalid(t *testing.T) {
	invalid := []string{
		``,
		`not jsonp`,
		`dr1005({"result":1})`,
		`dr1004({invalid})`,
	}
	for _, b := range invalid {
		_, err := ParseJSONP([]byte(b))
		if err == nil {
			t.Errorf("expected error for %q", b)
		}
	}
}

func TestGetInterfaceIP_invalid(t *testing.T) {
	_, err := GetInterfaceIP("nonexistent_interface_xyz")
	if err == nil {
		t.Error("expected error for nonexistent interface")
	}
}

func TestAuthenticate_timeout(t *testing.T) {
	client := &http.Client{Timeout: 1}
	_, err := Authenticate(
		client,
		"http://127.0.0.1:19999",
		",0,test",
		"pw",
		"1.2.3.4",
		"000000000000",
		"ua",
	)
	if err == nil {
		t.Error("expected connection error")
	}
}
