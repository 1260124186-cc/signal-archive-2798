package config

import "time"

type Settings struct {
	Address      string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
	MaxBodyBytes int64
	ExportSlots  int
}

func Default() Settings {
	return Settings{Address: "127.0.0.1:18081", ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxBodyBytes: 1 << 20, ExportSlots: 1}
}
