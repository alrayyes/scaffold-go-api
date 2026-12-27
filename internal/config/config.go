// Package config reads the service's settings. It is the one place an
// environment variable is declared.
package config

import (
	"fmt"
	"net"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// DefaultAddr is where the server listens when nothing says otherwise.
const DefaultAddr = ":8080"

// Config is every setting the service takes.
type Config struct {
	Addr string `mapstructure:"addr"`
}

// Load reads the settings and validates them. A flag beats its environment
// variable, which beats the default.
func Load(flags *pflag.FlagSet) (Config, error) {
	v := viper.New()
	v.SetDefault("addr", DefaultAddr)
	if err := v.BindEnv("addr", "ADDR"); err != nil {
		return Config{}, fmt.Errorf("bind ADDR: %w", err)
	}
	if err := v.BindPFlag("addr", flags.Lookup("addr")); err != nil {
		return Config{}, fmt.Errorf("bind --addr: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("read settings: %w", err)
	}
	return cfg, cfg.Validate()
}

// Validate reports the first setting the server can't start with, naming its
// environment variable.
func (c Config) Validate() error {
	_, port, err := net.SplitHostPort(c.Addr)
	if err == nil && port != "" {
		_, err = net.LookupPort("tcp", port)
	} else if err == nil {
		err = fmt.Errorf("address %s: missing port", c.Addr)
	}
	if err != nil {
		return fmt.Errorf("invalid ADDR (or --addr) %q: %w", c.Addr, err)
	}
	return nil
}
