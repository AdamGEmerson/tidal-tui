package config

import (
	"flag"
	"os"
)

type Config struct {
	MopidyURL string
}

func Load() Config {
	defaultURL := "ws://localhost:6680/mopidy/ws"
	if env := os.Getenv("MOPIDY_URL"); env != "" {
		defaultURL = env
	}

	url := flag.String("mopidy-url", defaultURL, "Mopidy WebSocket URL")
	flag.Parse()

	return Config{
		MopidyURL: *url,
	}
}
