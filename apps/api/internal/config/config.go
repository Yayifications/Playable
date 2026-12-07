package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL          string
	Port                 string
	Environment          string
	WebOrigin            string
	IdentitySecret       string
	InternalProxySecret  string
	TagApprovalThreshold int64
	TagReportThreshold   int64
	VoteRateLimit        int
	TagRateLimit         int
	SeedDevelopmentData  bool
	IGDBClientID         string
	IGDBClientSecret     string
}

func Load() (Config, error) {
	config := Config{
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		Port:                valueOrDefault("API_PORT", "8080"),
		Environment:         valueOrDefault("APP_ENV", "development"),
		WebOrigin:           valueOrDefault("WEB_ORIGIN", "http://localhost:3000"),
		IdentitySecret:      os.Getenv("ANONYMOUS_IDENTITY_SECRET"),
		InternalProxySecret: os.Getenv("INTERNAL_PROXY_SECRET"),
		SeedDevelopmentData: valueOrDefault("SEED_DEVELOPMENT_DATA", "false") == "true",
		IGDBClientID:        os.Getenv("IGDB_CLIENT_ID"),
		IGDBClientSecret:    os.Getenv("IGDB_CLIENT_SECRET"),
	}

	if config.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	if config.IdentitySecret == "" {
		return Config{}, fmt.Errorf("ANONYMOUS_IDENTITY_SECRET is required")
	}
	if config.Environment != "development" && len(config.IdentitySecret) < 32 {
		return Config{}, fmt.Errorf("ANONYMOUS_IDENTITY_SECRET must contain at least 32 characters outside development")
	}
	if config.Environment != "development" && len(config.InternalProxySecret) < 32 {
		return Config{}, fmt.Errorf("INTERNAL_PROXY_SECRET must contain at least 32 characters outside development")
	}
	if err := validateWebOrigin(config.WebOrigin, config.Environment != "development"); err != nil {
		return Config{}, err
	}

	var parseErr error
	if config.TagApprovalThreshold, parseErr = int64Value("TAG_APPROVAL_THRESHOLD", 5); parseErr != nil {
		return Config{}, parseErr
	}
	if config.TagReportThreshold, parseErr = int64Value("TAG_REPORT_THRESHOLD", 3); parseErr != nil {
		return Config{}, parseErr
	}
	if config.VoteRateLimit, parseErr = intValue("VOTE_RATE_LIMIT_PER_MINUTE", 10); parseErr != nil {
		return Config{}, parseErr
	}
	if config.TagRateLimit, parseErr = intValue("TAG_RATE_LIMIT_PER_MINUTE", 10); parseErr != nil {
		return Config{}, parseErr
	}

	return config, nil
}

func validateWebOrigin(value string, requireHTTPS bool) error {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("WEB_ORIGIN must be an origin without a path, query, fragment, or credentials")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("WEB_ORIGIN must use http or https")
	}
	if requireHTTPS && parsed.Scheme != "https" {
		return fmt.Errorf("WEB_ORIGIN must use https outside development")
	}
	return nil
}

func intValue(key string, fallback int) (int, error) {
	value, err := strconv.Atoi(valueOrDefault(key, strconv.Itoa(fallback)))
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", key)
	}
	return value, nil
}

func int64Value(key string, fallback int64) (int64, error) {
	value, err := strconv.ParseInt(valueOrDefault(key, strconv.FormatInt(fallback, 10)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return value, nil
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
