package config

import (
	"fmt"
	"os"
	"strings"
)

const AppName = "tsvault"

// Config holds the runtime knobs the engine and http layer read.
type Config struct {
	Dir  string
	Addr string
	Web  string
}

// FromEnv overlays environment overrides on a base config.
func FromEnv(base Config) Config {
	p := envPrefix()
	if v := os.Getenv(p + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(p + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(p + "_WEB"); v != "" {
		base.Web = v
	}
	return base
}

// Normalize fills defaults and validates the listen address.
func Normalize(c Config) (Config, error) {
	c.Dir = strings.TrimSpace(c.Dir)
	c.Addr = strings.TrimSpace(c.Addr)
	c.Web = strings.TrimSpace(c.Web)
	if c.Dir == "" {
		c.Dir = "data"
	}
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	if c.Web == "" {
		c.Web = "web"
	}
	if !ValidAddr(c.Addr) {
		return c, fmt.Errorf("addr %q must include port", c.Addr)
	}
	if !ValidDir(c.Dir) {
		return c, fmt.Errorf("dir %q is not usable", c.Dir)
	}
	return c, nil
}

func envPrefix() string {
	return strings.ToUpper(strings.ReplaceAll(AppName, "-", "_"))
}
