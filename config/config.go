package config

import (
	"time"

	"github.com/quic-go/quic-go"
)

func QuicCfg() *quic.Config{
	return &quic.Config{
		MaxIdleTimeout: 30*time.Second,
		KeepAlivePeriod: 10*time.Second,
	}
}