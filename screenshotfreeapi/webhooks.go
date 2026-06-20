package screenshotfreeapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// VerifyWebhookSignature verifies that a webhook payload was sent by
// ScreenshotFreeAPI and has not been tampered with.
//
// ScreenshotFreeAPI signs every webhook POST body with HMAC-SHA256 using your
// webhook secret and includes the hex-encoded digest in the
// X-ScreenshotFreeAPI-Signature request header.
//
// Parameters:
//   - rawBody: the unmodified HTTP request body bytes.
//   - signature: the value of the X-ScreenshotFreeAPI-Signature header.
//   - secret: your webhook signing secret.
//
// Returns true only when the signature is valid. Always use this function
// rather than a direct string comparison — it uses hmac.Equal which runs in
// constant time and is safe against timing attacks.
//
// Example:
//
//	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
//	    body, _ := io.ReadAll(r.Body)
//	    sig := r.Header.Get("X-ScreenshotFreeAPI-Signature")
//	    if !screenshotfreeapi.VerifyWebhookSignature(body, sig, os.Getenv("WEBHOOK_SECRET")) {
//	        http.Error(w, "invalid signature", http.StatusUnauthorized)
//	        return
//	    }
//	    // process body ...
//	})
func VerifyWebhookSignature(rawBody []byte, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	// hmac.Equal requires []byte; compare the hex strings converted to bytes so
	// the comparison is still constant-time.
	return hmac.Equal([]byte(expected), []byte(signature))
}
