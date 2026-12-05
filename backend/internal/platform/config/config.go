package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func Env(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}
func Required(key string) string {
	s := os.Getenv(key)
	if s == "" {
		panic(fmt.Sprintf("%s is required", key))
	}
	return s
}
func Duration(key string, fallback time.Duration) time.Duration {
	s := os.Getenv(key)
	if s == "" {
		return fallback
	}
	n, err := time.ParseDuration(s)
	if err != nil || n <= 0 {
		panic("invalid " + key)
	}
	return n
}
func Bool(key string, fallback bool) bool {
	s := os.Getenv(key)
	if s == "" {
		return fallback
	}
	b, err := strconv.ParseBool(s)
	if err != nil {
		panic("invalid " + key)
	}
	return b
}
