//go:build !windows

package main

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// githubAPI is GitHub's API; tests replace it.
const githubAPI = "https://api.github.com"

// runGH runs the real gh with args, signed in as the app: a token for the
// configured repository alone, good for an hour, made for this command.
func runGH(args []string) error {
	c, err := loadConfig(os.Getenv(configEnv))
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	token, err := c.token(ctx, githubAPI, time.Now())
	if err != nil {
		return fmt.Errorf("signing in as the GitHub App: %w", err)
	}

	cmd := exec.CommandContext(ctx, c.GH, args...) //nolint:gosec // gh, as configured

	cmd.Env = append(os.Environ(), "GH_TOKEN="+token)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	return cmd.Run()
}

// token asks for an installation access token for the repository.
func (c *config) token(ctx context.Context, api string, now time.Time) (string, error) {
	data, err := os.ReadFile(c.AppKey) //nolint:gosec // as configured
	if err != nil {
		return "", err
	}

	jwt, err := appJWT(c.AppID, data, now)
	if err != nil {
		return "", err
	}

	_, name, ok := strings.Cut(c.Repo, "/")
	if !ok {
		return "", fmt.Errorf("repo %q: want owner/name", c.Repo)
	}

	var installation struct {
		ID int64 `json:"id"`
	}
	if err := call(ctx, http.MethodGet, api+"/repos/"+c.Repo+"/installation", jwt, "", &installation); err != nil {
		return "", err
	}

	body, err := json.Marshal(map[string][]string{"repositories": {name}})
	if err != nil {
		return "", err
	}

	var made struct {
		Token string `json:"token"`
	}

	url := fmt.Sprintf("%s/app/installations/%d/access_tokens", api, installation.ID)
	if err := call(ctx, http.MethodPost, url, jwt, string(body), &made); err != nil {
		return "", err
	}

	if made.Token == "" {
		return "", errors.New("GitHub returned no token")
	}

	return made.Token, nil
}

// call sends one request to GitHub's API and decodes its answer into out.
func call(ctx context.Context, method, url, bearer, body string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body)) //nolint:gosec // GitHub's API
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Do(req) //nolint:gosec // GitHub's API
	if err != nil {
		return err
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s %s: %s", method, url, resp.Status)
	}

	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

// appJWT is the RS256 token a GitHub App authenticates as itself with. It
// starts a minute ago, for a clock ahead of GitHub's.
func appJWT(id string, keyPEM []byte, now time.Time) (string, error) {
	block, _ := pem.Decode(keyPEM)
	if block == nil {
		return "", errors.New("the app's key is not PEM")
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("the app's key: %w", err)
	}

	claims, err := json.Marshal(map[string]any{
		"iss": id,
		"iat": now.Add(-time.Minute).Unix(),
		"exp": now.Add(5 * time.Minute).Unix(),
	})
	if err != nil {
		return "", err
	}

	enc := base64.RawURLEncoding
	signed := enc.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signed))

	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}

	return signed + "." + enc.EncodeToString(sig), nil
}
