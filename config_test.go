package main

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	content := `config campus-auth general
	option enabled '1'
	option port '9090'
	option interface 'wwan'
	option portal_url 'https://my.school.edu.cn'
	option user_account ',0,2025041700208'
	option user_password '531341'
	option user_mac 'aabbccddeeff'
	option check_url 'http://example.com/check'
	option keepalive_interval '120'
`

	f, err := os.CreateTemp("", "campus-auth-test-*.conf")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	if _, err := f.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	f.Close()

	cfg, err := LoadConfig(f.Name())
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Port != 9090 {
		t.Errorf("Port = %d, want 9090", cfg.Port)
	}
	if cfg.Interface != "wwan" {
		t.Errorf("Interface = %q, want wwan", cfg.Interface)
	}
	if cfg.PortalURL != "https://my.school.edu.cn" {
		t.Errorf("PortalURL = %q, want https://my.school.edu.cn", cfg.PortalURL)
	}
	if cfg.UserAccount != ",0,2025041700208" {
		t.Errorf("UserAccount = %q, want ,0,2025041700208", cfg.UserAccount)
	}
	if cfg.UserPassword != "531341" {
		t.Errorf("UserPassword = %q, want 531341", cfg.UserPassword)
	}
	if cfg.UserMAC != "aabbccddeeff" {
		t.Errorf("UserMAC = %q, want aabbccddeeff", cfg.UserMAC)
	}
	if cfg.CheckURL != "http://example.com/check" {
		t.Errorf("CheckURL = %q, want http://example.com/check", cfg.CheckURL)
	}
	if cfg.KeepaliveInterval != 120 {
		t.Errorf("KeepaliveInterval = %d, want 120", cfg.KeepaliveInterval)
	}
	if !cfg.Enabled {
		t.Error("Enabled = false, want true")
	}
}

func TestLoadConfig_defaults(t *testing.T) {
	content := `config campus-auth general
	option enabled '1'
`
	f, err := os.CreateTemp("", "campus-auth-test-*.conf")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())

	if _, err := f.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	f.Close()

	cfg, err := LoadConfig(f.Name())
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Port != 8888 {
		t.Errorf("Port = %d, want default 8888", cfg.Port)
	}
}
