package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfgPath := flag.String("config", "/etc/config/campus-auth", "path to UCI config file")
	port := flag.Int("port", 0, "listen port (overrides config)")
	iface := flag.String("interface", "", "auth interface (overrides config)")
	flag.Parse()

	cfg, err := LoadConfig(*cfgPath)
	if err != nil {
		log.Printf("Warning: using defaults (%v)", err)
		cfg = DefaultConfig()
	}
	if *port > 0 {
		cfg.Port = *port
	}
	if *iface != "" {
		cfg.Interface = *iface
	}

	log.Printf("Campus-Auth v2.0 starting")
	log.Printf("  Listen port: %d", cfg.Port)
	log.Printf("  Auth interface: %s", cfg.Interface)
	log.Printf("  Portal URL: %s", cfg.PortalURL)
	log.Printf("  Check URL: %s", cfg.CheckURL)

	sess := NewSession(cfg)
	go sess.Run()

	srv, err := NewServer(cfg, *cfgPath, sess)
	if err != nil {
		log.Fatal(err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Print("Shutting down...")
		srv.Close()
		sess.Stop()
		os.Exit(0)
	}()

	log.Fatal(srv.ListenAndServe())
}
