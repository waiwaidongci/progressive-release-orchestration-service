package config

import (
	"os"
	"strconv"
	"time"
)

func durationEnv(name string, current time.Duration) time.Duration {
	if v := os.Getenv(name); v != "" {
		if d, e := time.ParseDuration(v); e == nil {
			return d
		}
	}
	return current
}
func intEnv(name string, current int) int {
	if v := os.Getenv(name); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			return n
		}
	}
	return current
}
func ApplyEnv(c Config) Config {
	c.ReadTimeout = durationEnv("RELEASE_READ_TIMEOUT", c.ReadTimeout)
	c.WriteTimeout = durationEnv("RELEASE_WRITE_TIMEOUT", c.WriteTimeout)
	c.ShutdownTimeout = durationEnv("RELEASE_SHUTDOWN_TIMEOUT", c.ShutdownTimeout)
	return c
}
