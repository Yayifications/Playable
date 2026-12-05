package httpapi

import "testing"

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
