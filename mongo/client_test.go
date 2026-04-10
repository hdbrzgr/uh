package mongo

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig("mongodb://localhost:27017")
	if cfg.URI != "mongodb://localhost:27017" {
		t.Fatalf("expected URI, got %s", cfg.URI)
	}
	if cfg.Timeout != 10*time.Second {
		t.Fatalf("expected 10s timeout, got %v", cfg.Timeout)
	}
}

func TestWithTimeout(t *testing.T) {
	cfg := defaultConfig("mongodb://localhost:27017")
	opt := WithTimeout(5 * time.Second)
	opt(&cfg)
	if cfg.Timeout != 5*time.Second {
		t.Fatalf("expected 5s timeout, got %v", cfg.Timeout)
	}
}

func TestWithAuth(t *testing.T) {
	cfg := defaultConfig("mongodb://localhost:27017")
	opt := WithAuth("user", "pass")
	opt(&cfg)
	if cfg.Auth == nil {
		t.Fatal("expected auth config")
	}
	if cfg.Auth.Username != "user" || cfg.Auth.Password != "pass" {
		t.Fatalf("expected user/pass, got %s/%s", cfg.Auth.Username, cfg.Auth.Password)
	}
}

func TestWithReplicaSet(t *testing.T) {
	cfg := defaultConfig("mongodb://localhost:27017")
	opt := WithReplicaSet("rs0")
	opt(&cfg)
	if cfg.ReplicaSet != "rs0" {
		t.Fatalf("expected rs0, got %s", cfg.ReplicaSet)
	}
}

func TestWithMaxPoolSize(t *testing.T) {
	cfg := defaultConfig("mongodb://localhost:27017")
	opt := WithMaxPoolSize(200)
	opt(&cfg)
	if cfg.MaxPoolSize != 200 {
		t.Fatalf("expected 200, got %d", cfg.MaxPoolSize)
	}
}

func TestWithMinPoolSize(t *testing.T) {
	cfg := defaultConfig("mongodb://localhost:27017")
	opt := WithMinPoolSize(10)
	opt(&cfg)
	if cfg.MinPoolSize != 10 {
		t.Fatalf("expected 10, got %d", cfg.MinPoolSize)
	}
}
