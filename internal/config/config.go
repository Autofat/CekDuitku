package config

import (
	"fmt"
	"net"
	"os"
)

type Config struct {
	Listen string
	DBPath string
}

// Load membaca environment variable. Backend hanya boleh mendengarkan di 127.0.0.1;
// akses dari luar lewat Cloudflare Tunnel.
func Load() (Config, error) {
	c := Config{Listen: "127.0.0.1:8080", DBPath: "cekduitku.db"}
	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		c.Listen = v
	}
	if v := os.Getenv("DB_PATH"); v != "" {
		c.DBPath = v
	}
	host, _, err := net.SplitHostPort(c.Listen)
	if err != nil || host != "127.0.0.1" {
		return c, fmt.Errorf("LISTEN_ADDR harus 127.0.0.1:<port>, bukan %q", c.Listen)
	}
	return c, nil
}
