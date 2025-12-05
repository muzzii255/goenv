package goenv

import (
	"testing"
)

func BenchmarkLoadEnv(b *testing.B) {
	type Config struct {
		DB_HOST string `env:"DB_HOST"`
		DB_PORT int    `env:"DB_PORT,default:5432"`
		TEST    string `env:"TEST"`
		TEST2   string `env:"TEST2 default:deez"`
		TEST3   string `env:"TEST3"`
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cfg := &Config{}
		LoadEnv(cfg, false)
	}
}
