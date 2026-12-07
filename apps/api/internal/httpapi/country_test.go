package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestVerifiedCountryRequiresFreshValidSignature(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	secret := []byte("a-different-internal-secret-with-32-characters")
	timestamp := strconv.FormatInt(now.Unix(), 10)
	signature := signCountryForTest(secret, "SV", timestamp)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest("POST", "/", nil)
	ctx.Request.Header.Set(countryHeader, "sv")
	ctx.Request.Header.Set(countryTimeHeader, timestamp)
	ctx.Request.Header.Set(countrySigHeader, signature)
	if got := verifiedCountry(ctx, secret, now); got != "SV" {
		t.Fatalf("verifiedCountry() = %q, want SV", got)
	}

	ctx.Request.Header.Set(countrySigHeader, signCountryForTest(secret, "US", timestamp))
	if got := verifiedCountry(ctx, secret, now); got != "" {
		t.Fatalf("verifiedCountry() accepted mismatched signature: %q", got)
	}
	ctx.Request.Header.Set(countrySigHeader, signature)
	if got := verifiedCountry(ctx, secret, now.Add(6*time.Minute)); got != "" {
		t.Fatalf("verifiedCountry() accepted stale signature: %q", got)
	}
}

func signCountryForTest(secret []byte, country, timestamp string) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(country + "\n" + timestamp))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
