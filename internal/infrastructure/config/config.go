package config

import (
	"bufio"
	"os"
	"strings"
	"time"
)

type Config struct {
	Address                                    string
	ReadTimeout, WriteTimeout, ShutdownTimeout time.Duration
	WorkerInterval                             time.Duration
}

type fileConfig struct {
	Server struct {
		Address         string `yaml:"address"`
		ReadTimeout     string `yaml:"read_timeout"`
		WriteTimeout    string `yaml:"write_timeout"`
		ShutdownTimeout string `yaml:"shutdown_timeout"`
	} `yaml:"server"`
	Deployment struct {
		WorkerInterval string `yaml:"worker_interval"`
	} `yaml:"deployment"`
}

func Default() Config {
	return Config{Address: ":8088", ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, ShutdownTimeout: 15 * time.Second, WorkerInterval: 2 * time.Second}
}
func Load() Config {
	c := Default()
	path := os.Getenv("RELEASE_CONFIG")
	if path == "" {
		path = "configs/config.yaml"
	}
	if file, err := os.Open(path); err == nil {
		raw := scanConfig(file)
		_ = file.Close()
		if raw.Server.Address != "" {
			c.Address = raw.Server.Address
		}
		c.ReadTimeout = parsedDuration(raw.Server.ReadTimeout, c.ReadTimeout)
		c.WriteTimeout = parsedDuration(raw.Server.WriteTimeout, c.WriteTimeout)
		c.ShutdownTimeout = parsedDuration(raw.Server.ShutdownTimeout, c.ShutdownTimeout)
		c.WorkerInterval = parsedDuration(raw.Deployment.WorkerInterval, c.WorkerInterval)
	}
	if v := os.Getenv("RELEASE_ADDR"); v != "" {
		c.Address = v
	}
	return ApplyEnv(c)
}

func scanConfig(file *os.File) fileConfig {
	return scanLines(bufio.NewScanner(file))
}

func scanLines(scanner *bufio.Scanner) fileConfig {
	var raw fileConfig
	section := ""
	for scanner.Scan() {
		line := strings.TrimSpace(strings.SplitN(scanner.Text(), "#", 2)[0])
		if line == "" {
			continue
		}
		if strings.HasSuffix(line, ":") {
			section = strings.TrimSuffix(line, ":")
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := strings.TrimSpace(parts[0]), strings.Trim(strings.TrimSpace(parts[1]), "\"")
		switch section + "." + key {
		case "server.address":
			raw.Server.Address = value
		case "server.read_timeout":
			raw.Server.ReadTimeout = value
		case "server.write_timeout":
			raw.Server.WriteTimeout = value
		case "server.shutdown_timeout":
			raw.Server.ShutdownTimeout = value
		case "deployment.worker_interval":
			raw.Deployment.WorkerInterval = value
		}
	}
	return raw
}

func merge(c Config, raw fileConfig) Config {
	if raw.Server.Address != "" {
		c.Address = raw.Server.Address
	}
	c.ReadTimeout = parsedDuration(raw.Server.ReadTimeout, c.ReadTimeout)
	c.WriteTimeout = parsedDuration(raw.Server.WriteTimeout, c.WriteTimeout)
	c.ShutdownTimeout = parsedDuration(raw.Server.ShutdownTimeout, c.ShutdownTimeout)
	c.WorkerInterval = parsedDuration(raw.Deployment.WorkerInterval, c.WorkerInterval)
	return c
}

func parsedDuration(value string, fallback time.Duration) time.Duration {
	if value == "" {
		return fallback
	}
	if d, err := time.ParseDuration(value); err == nil {
		return d
	}
	return fallback
}
