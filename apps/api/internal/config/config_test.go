package config

import (
	"strings"
	"testing"
)

func TestProductionSecurityConfiguration(t *testing.T) {
	setRequiredEnvironment(t)

	t.Run("accepts secure production values", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("WEB_ORIGIN", "https://playable.example")
		t.Setenv("ANONYMOUS_IDENTITY_SECRET", strings.Repeat("s", 32))
		if _, err := Load(); err != nil {
			t.Fatalf("Load() error = %v", err)
		}
	})

	t.Run("rejects a short production identity secret", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("WEB_ORIGIN", "https://playable.example")
		t.Setenv("ANONYMOUS_IDENTITY_SECRET", "short-secret")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "at least 32") {
			t.Fatalf("Load() error = %v, want minimum secret length error", err)
		}
	})

	t.Run("rejects a short production proxy secret", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("WEB_ORIGIN", "https://playable.example")
		t.Setenv("ANONYMOUS_IDENTITY_SECRET", strings.Repeat("s", 32))
		t.Setenv("INTERNAL_PROXY_SECRET", "short-secret")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "INTERNAL_PROXY_SECRET") {
			t.Fatalf("Load() error = %v, want proxy secret error", err)
		}
	})

	t.Run("rejects a non-HTTPS production origin", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("WEB_ORIGIN", "http://playable.example")
		t.Setenv("ANONYMOUS_IDENTITY_SECRET", strings.Repeat("s", 32))
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "https") {
			t.Fatalf("Load() error = %v, want HTTPS origin error", err)
		}
	})

	t.Run("rejects an origin containing a path", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("WEB_ORIGIN", "https://playable.example/app")
		t.Setenv("ANONYMOUS_IDENTITY_SECRET", strings.Repeat("s", 32))
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "without a path") {
			t.Fatalf("Load() error = %v, want invalid origin error", err)
		}
	})
}

func TestDevelopmentAllowsLocalHTTPOrigin(t *testing.T) {
	setRequiredEnvironment(t)
	t.Setenv("APP_ENV", "development")
	t.Setenv("WEB_ORIGIN", "http://localhost:3000")
	t.Setenv("ANONYMOUS_IDENTITY_SECRET", "local-secret")
	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
}

func setRequiredEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://playable:playable@localhost:5432/playable")
	t.Setenv("VOTE_RATE_LIMIT_PER_MINUTE", "10")
	t.Setenv("TAG_RATE_LIMIT_PER_MINUTE", "10")
	t.Setenv("TAG_APPROVAL_THRESHOLD", "5")
	t.Setenv("TAG_REPORT_THRESHOLD", "3")
	t.Setenv("INTERNAL_PROXY_SECRET", strings.Repeat("p", 32))
}
