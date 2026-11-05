package api

import (
	"strings"
	"testing"
)

// 与 Android PinHasher.kt 同一套编码：`迭代次数:salt(base64):hash(base64)`。
// 期望值由 Python hashlib.pbkdf2_hmac 独立算出，确认服务端实现符合 RFC 8018，
// 从而保证手机端生成的 verifier 在电视上、电视生成的 verifier 在服务端都能验通。
func TestPINVerifierMatchesStandardPBKDF2(t *testing.T) {
	const vector = "1000:AAECAwQFBgcICQoLDA0ODw==:bjhJERvo0wcGNCIGZuk8Vdv9dekj8001cWgFRkwKfq8="
	if !verifyPINVerifier("123456", vector) {
		t.Fatal("standard PBKDF2 vector rejected")
	}
	if verifyPINVerifier("123457", vector) {
		t.Fatal("wrong pin accepted")
	}
	for _, bad := range []string{"", "1000:only-two", "x:AAEC:AAAA", "0:AAECAwQFBgcICQoLDA0ODw==:AAAA"} {
		if verifyPINVerifier("123456", bad) {
			t.Fatalf("malformed verifier accepted: %q", bad)
		}
	}
}

func TestPINVerifierRoundTrip(t *testing.T) {
	verifier, err := makePINVerifier("654321")
	if err != nil {
		t.Fatalf("make verifier: %v", err)
	}
	parts := strings.Split(verifier, ":")
	if len(parts) != 3 || parts[0] != "20000" {
		t.Fatalf("unexpected verifier format: %s", verifier)
	}
	if !verifyPINVerifier("654321", verifier) {
		t.Fatal("round trip failed")
	}
	if verifyPINVerifier("654322", verifier) {
		t.Fatal("wrong pin accepted")
	}
	// 同一个人两次设置 PIN 必须得到不同盐值，避免彩虹表复用。
	another, _ := makePINVerifier("654321")
	if another == verifier {
		t.Fatal("salt is not random")
	}
}
