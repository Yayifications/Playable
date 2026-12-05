package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

const identityCookieName = "playable_identity"
const identityContextKey = "participationIdentity"

type IdentityStore interface {
	TouchParticipationIdentity(context.Context, pgtype.UUID) error
}

type identityManager struct {
	secret []byte
	secure bool
	store  IdentityStore
}

func (manager identityManager) optional() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		cookie, err := ctx.Cookie(identityCookieName)
		if err == nil {
			if identity, valid := manager.verify(cookie); valid {
				ctx.Set(identityContextKey, identity)
			}
		}
		ctx.Next()
	}
}

func (manager identityManager) require() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		identity, exists := contextIdentity(ctx)
		if !exists {
			var err error
			identity, err = newIdentityUUID()
			if err != nil {
				writeError(ctx, http.StatusInternalServerError, "identity_error", "An anonymous identity could not be created.")
				ctx.Abort()
				return
			}
			ctx.Set(identityContextKey, identity)
		}

		if manager.store == nil || manager.store.TouchParticipationIdentity(ctx.Request.Context(), identity) != nil {
			writeError(ctx, http.StatusInternalServerError, "identity_error", "The anonymous identity could not be saved.")
			ctx.Abort()
			return
		}

		manager.setCookie(ctx, identity)
		ctx.Next()
	}
}

func (manager identityManager) setCookie(ctx *gin.Context, identity pgtype.UUID) {
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name: identityCookieName, Value: manager.sign(identity), Path: "/",
		MaxAge: 365 * 24 * 60 * 60, Expires: time.Now().AddDate(1, 0, 0),
		HttpOnly: true, Secure: manager.secure, SameSite: http.SameSiteLaxMode,
	})
}

func (manager identityManager) sign(identity pgtype.UUID) string {
	id := uuidText(identity)
	mac := hmac.New(sha256.New, manager.secret)
	_, _ = mac.Write([]byte(id))
	return id + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (manager identityManager) verify(value string) (pgtype.UUID, bool) {
	id, signature, found := strings.Cut(value, ".")
	if !found {
		return pgtype.UUID{}, false
	}
	provided, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil {
		return pgtype.UUID{}, false
	}
	mac := hmac.New(sha256.New, manager.secret)
	_, _ = mac.Write([]byte(id))
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return pgtype.UUID{}, false
	}
	parsed, err := parseUUID(id)
	return parsed, err == nil
}

func newIdentityUUID() (pgtype.UUID, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return pgtype.UUID{}, err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return pgtype.UUID{Bytes: bytes, Valid: true}, nil
}

func contextIdentity(ctx *gin.Context) (pgtype.UUID, bool) {
	value, exists := ctx.Get(identityContextKey)
	identity, valid := value.(pgtype.UUID)
	return identity, exists && valid && identity.Valid
}

func requiredIdentity(ctx *gin.Context) (pgtype.UUID, bool) {
	identity, ok := contextIdentity(ctx)
	if !ok {
		writeError(ctx, http.StatusUnauthorized, "identity_required", "An anonymous participation identity is required.")
	}
	return identity, ok
}

func uuidText(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	b := value.Bytes
	return strings.ToLower(base64UUID(b))
}

func base64UUID(b [16]byte) string {
	const hex = "0123456789abcdef"
	result := make([]byte, 36)
	positions := []int{8, 13, 18, 23}
	for _, position := range positions {
		result[position] = '-'
	}
	j := 0
	for i := 0; i < 16; i++ {
		for j == 8 || j == 13 || j == 18 || j == 23 {
			j++
		}
		result[j], result[j+1] = hex[b[i]>>4], hex[b[i]&0x0f]
		j += 2
	}
	return string(result)
}
