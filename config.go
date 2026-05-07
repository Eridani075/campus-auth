package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port              int    `json:"port"`
	Interface         string `json:"interface"`
	PortalURL         string `json:"portal_url"`
	DNS               string `json:"dns"`
	UserAccount       string `json:"user_account"`
	UserPassword      string `json:"user_password"`
	UserMAC           string `json:"user_mac"`
	CheckURL          string `json:"check_url"`
	KeepaliveInterval int    `json:"keepalive_interval"`
	UserAgent         string `json:"user_agent"`
	Enabled           bool   `json:"enabled"`
}

func DefaultConfig() *Config {
	return &Config{
		Port:              8888,
		Interface:         "wan",
		PortalURL:         "http://rz.cqc.edu.cn:801",
		UserAccount:       "",
		UserPassword:      "",
		UserMAC:           "000000000000",
		CheckURL:          "http://connect.rom.miui.com/generate_204",
		KeepaliveInterval: 300,
		UserAgent:         "Mozilla/5.0 (Linux; OpenWrt; Campus-Auth/2.0) Go-http-client/2.0",
		Enabled:           true,
	}
}

func LoadConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open config: %w", err)
	}
	defer f.Close()

	cfg := DefaultConfig()
	var inSection bool

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "config") {
			parts := strings.Fields(line)
			inSection = len(parts) >= 2 && parts[1] == "campus-auth"
			continue
		}

		if !inSection {
			continue
		}

		if strings.HasPrefix(line, "option") {
			rest := strings.TrimPrefix(line, "option")
			rest = strings.TrimSpace(rest)

			key, val := parseOption(rest)
			if key == "" {
				continue
			}
			applyOption(cfg, key, val)
		}
	}

	return cfg, scanner.Err()
}

func parseOption(line string) (key, val string) {
	idx := strings.Index(line, " ")
	if idx < 0 {
		return "", ""
	}
	key = strings.TrimSpace(line[:idx])
	val = strings.TrimSpace(line[idx+1:])
	val = strings.Trim(val, "'\"")
	return key, val
}

func SaveConfig(path string, cfg *Config) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("cannot write config: %w", err)
	}
	defer f.Close()

	fmt.Fprintf(f, "config campus-auth 'general'\n")
	fmt.Fprintf(f, "\toption enabled '%d'\n", btoi(cfg.Enabled))
	fmt.Fprintf(f, "\toption port '%d'\n", cfg.Port)
	fmt.Fprintf(f, "\toption interface '%s'\n", cfg.Interface)
	fmt.Fprintf(f, "\toption portal_url '%s'\n", cfg.PortalURL)
	fmt.Fprintf(f, "\toption dns '%s'\n", cfg.DNS)
	fmt.Fprintf(f, "\toption user_account '%s'\n", cfg.UserAccount)
	fmt.Fprintf(f, "\toption user_password '%s'\n", cfg.UserPassword)
	fmt.Fprintf(f, "\toption user_mac '%s'\n", cfg.UserMAC)
	fmt.Fprintf(f, "\toption check_url '%s'\n", cfg.CheckURL)
	fmt.Fprintf(f, "\toption keepalive_interval '%d'\n", cfg.KeepaliveInterval)
	fmt.Fprintf(f, "\toption user_agent '%s'\n", cfg.UserAgent)
	return nil
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func applyOption(cfg *Config, key, val string) {
	switch key {
	case "enabled":
		cfg.Enabled = val == "1" || val == "true" || val == "yes"
	case "port":
		if p, err := strconv.Atoi(val); err == nil && p > 0 {
			cfg.Port = p
		}
	case "interface":
		cfg.Interface = val
	case "portal_url":
		cfg.PortalURL = val
	case "dns":
		cfg.DNS = val
	case "user_account":
		cfg.UserAccount = val
	case "user_password":
		cfg.UserPassword = val
	case "user_mac":
		cfg.UserMAC = val
	case "check_url":
		cfg.CheckURL = val
	case "keepalive_interval":
		if i, err := strconv.Atoi(val); err == nil && i > 0 {
			cfg.KeepaliveInterval = i
		}
	case "user_agent":
		cfg.UserAgent = val
	}
}
