package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

type recordingIdentityStore struct {
	touches int
}

func (store *recordingIdentityStore) TouchParticipationIdentity(context.Context, pgtype.UUID) error {
	store.touches++
	return nil
}

func TestIdentityCookieSignatureRoundTripAndTamperDetection(t *testing.T) {
	manager := identityManager{secret: []byte("test-secret-that-is-not-used-outside-tests")}
	identity, err := newIdentityUUID()
	if err != nil {
		t.Fatalf("newIdentityUUID() error = %v", err)
	}

	signed := manager.sign(identity)
	verified, ok := manager.verify(signed)
	if !ok || verified != identity {
		t.Fatalf("verify(sign(identity)) = %#v, %v", verified, ok)
	}

	if _, ok := manager.verify(signed + "tampered"); ok {
		t.Fatal("tampered cookie was accepted")
	}
	if _, ok := manager.verify("not-a-cookie"); ok {
		t.Fatal("malformed cookie was accepted")
	}
}

func TestIdentityCookieHTTPAttributesAndRenewal(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &recordingIdentityStore{}
	manager := identityManager{
		secret: []byte("test-secret-that-is-not-used-outside-tests"),
		secure: true,
		store:  store,
	}
	router := gin.New()
	router.Use(manager.optional())
	router.POST("/participate", manager.require(), func(ctx *gin.Context) { ctx.Status(http.StatusNoContent) })

	beforeCreation := time.Now()
	firstRequest := httptest.NewRequest(http.MethodPost, "/participate", nil)
	firstResponse := httptest.NewRecorder()
	router.ServeHTTP(firstResponse, firstRequest)
	firstCookies := firstResponse.Result().Cookies()
	if len(firstCookies) != 1 {
		t.Fatalf("created cookies = %d, want 1", len(firstCookies))
	}
	created := firstCookies[0]
	assertIdentityCookie(t, created, beforeCreation)

	secondRequest := httptest.NewRequest(http.MethodPost, "/participate", nil)
	secondRequest.AddCookie(created)
	secondResponse := httptest.NewRecorder()
	router.ServeHTTP(secondResponse, secondRequest)
	secondCookies := secondResponse.Result().Cookies()
	if len(secondCookies) != 1 {
		t.Fatalf("renewed cookies = %d, want 1", len(secondCookies))
	}
	renewed := secondCookies[0]
	assertIdentityCookie(t, renewed, time.Now())
	if renewed.Value != created.Value {
		t.Fatal("renewal changed the participation identity")
	}
	if store.touches != 2 {
		t.Fatalf("identity touches = %d, want 2", store.touches)
	}
}

func assertIdentityCookie(t *testing.T, cookie *http.Cookie, issuedAt time.Time) {
	t.Helper()
	if cookie.Name != identityCookieName || cookie.Path != "/" {
		t.Fatalf("cookie name/path = %q/%q", cookie.Name, cookie.Path)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie flags = HttpOnly:%v Secure:%v SameSite:%v", cookie.HttpOnly, cookie.Secure, cookie.SameSite)
	}
	if cookie.MaxAge != 365*24*60*60 {
		t.Fatalf("cookie MaxAge = %d, want one year", cookie.MaxAge)
	}
	minimumExpiry := issuedAt.AddDate(1, 0, 0).Add(-2 * time.Second)
	maximumExpiry := time.Now().AddDate(1, 0, 0).Add(2 * time.Second)
	if cookie.Expires.Before(minimumExpiry) || cookie.Expires.After(maximumExpiry) {
		t.Fatalf("cookie expiry = %v, want approximately one year", cookie.Expires)
	}
}
