package config

import (
	"os"
	"strings"
)

// ServiceURL reads a service address, keeping local runs usable without settings.
func ServiceURL(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		value = fallback
	}
	return strings.TrimRight(value, "/")
}
