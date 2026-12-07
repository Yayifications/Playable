package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	countryContextKey = "playable.country"
	countryHeader     = "X-Playable-Country"
	countryTimeHeader = "X-Playable-Country-Timestamp"
	countrySigHeader  = "X-Playable-Country-Signature"
)

func countryAttribution(secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if country := verifiedCountry(ctx, []byte(secret), time.Now()); country != "" {
			ctx.Set(countryContextKey, country)
		}
		ctx.Next()
	}
}

func verifiedCountry(ctx *gin.Context, secret []byte, now time.Time) string {
	country := strings.ToUpper(strings.TrimSpace(ctx.GetHeader(countryHeader)))
	if len(secret) == 0 || !validCountryCode(country) {
		return ""
	}
	timestamp := ctx.GetHeader(countryTimeHeader)
	unixTime, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || now.Sub(time.Unix(unixTime, 0)).Abs() > 5*time.Minute {
		return ""
	}
	provided, err := base64.RawURLEncoding.DecodeString(ctx.GetHeader(countrySigHeader))
	if err != nil {
		return ""
	}
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(country + "\n" + timestamp))
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return ""
	}
	return country
}

func validCountryCode(value string) bool {
	if len(value) != 2 || value[0] < 'A' || value[0] > 'Z' || value[1] < 'A' || value[1] > 'Z' {
		return false
	}
	switch value {
	case "XX", "ZZ":
		return false
	default:
		return true
	}
}

func requestCountry(ctx *gin.Context) string {
	value, _ := ctx.Get(countryContextKey)
	country, _ := value.(string)
	return country
}
