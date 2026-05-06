package main

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"syscall"
)

func ListInterfaces() ([]string, error) {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if name == "lo" {
			continue
		}
		devPath := filepath.Join("/sys/class/net", name, "device")
		if _, err := os.Stat(devPath); os.IsNotExist(err) {
		}
		names = append(names, name)
	}
	return names, nil
}

func bindControl(iface string) func(string, string, syscall.RawConn) error {
	if iface == "" {
		return nil
	}
	return func(_, _ string, c syscall.RawConn) error {
		return c.Control(func(fd uintptr) {
			syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, 25, iface)
		})
	}
}

func BindDialer(iface string) *net.Dialer {
	return &net.Dialer{Control: bindControl(iface)}
}

func NewResolver(iface, dnsServer string) *net.Resolver {
	if dnsServer == "" {
		return nil
	}
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			addr := net.JoinHostPort(dnsServer, "53")
			d := &net.Dialer{Control: bindControl(iface)}
			return d.DialContext(ctx, network, addr)
		},
	}
}

func BoundDialContext(iface string, resolver *net.Resolver) func(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Control: bindControl(iface)}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if resolver != nil {
			ips, err := resolver.LookupHost(ctx, host)
			if err == nil && len(ips) > 0 {
				addr = net.JoinHostPort(ips[0], port)
			}
		}
		return dialer.DialContext(ctx, network, addr)
	}
}
