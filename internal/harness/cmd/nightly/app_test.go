//go:build !windows

package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The app signs in with a token its key verifies, and asks for access to
// the configured repository alone.
func TestToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "app.pem")

	data := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	now := time.Unix(1_800_000_000, 0)

	var asked string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), ".")
		if len(parts) != 3 {
			t.Errorf("not a JWT: %q", parts)

			return
		}

		sig, _ := base64.RawURLEncoding.DecodeString(parts[2])

		sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, sum[:], sig); err != nil {
			t.Error(err)
		}

		var claims struct {
			Iss string `json:"iss"`
			Iat int64  `json:"iat"`
			Exp int64  `json:"exp"`
		}

		raw, _ := base64.RawURLEncoding.DecodeString(parts[1])
		if err := json.Unmarshal(raw, &claims); err != nil || claims.Iss != "42" || claims.Iat >= now.Unix() || claims.Exp <= now.Unix() {
			t.Errorf("claims %s, %v", raw, err)
		}

		if r.URL.Path == "/repos/owner/name/installation" {
			_, _ = io.WriteString(w, `{"id": 7}`)
			return
		}

		if r.Method != http.MethodPost || r.URL.Path != "/app/installations/7/access_tokens" {
			t.Errorf("%s %s", r.Method, r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)

		asked = string(body)

		w.WriteHeader(http.StatusCreated)

		_, _ = io.WriteString(w, `{"token": "made"}`)
	}))
	defer srv.Close()

	c := &config{AppID: "42", AppKey: path, Repo: "owner/name"}

	got, err := c.token(t.Context(), srv.URL, now)
	if err != nil || got != "made" {
		t.Errorf("token %q, %v", got, err)
	}

	if want := `{"repositories":["name"]}`; asked != want {
		t.Errorf("asked for %s; want %s", asked, want)
	}
}
