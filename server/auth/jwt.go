package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gogu-x/platform/conf"
	"github.com/golang-jwt/jwt/v5"
)

const (
	TokenTypeProject = "project"
	TokenTypePlayer  = "player"
)

type claims struct {
	Type      string `json:"t"`
	UID       uint64 `json:"uid"`
	ProjectID string `json:"pid,omitempty"`
	jwt.RegisteredClaims
}

type projectTokenClaims struct {
	Type      string `json:"t"`
	ProjectID string `json:"pid"`
	AppKey    string `json:"ak,omitempty"`
	Scope     string `json:"scope,omitempty"`
	jwt.RegisteredClaims
}

func projectSigningKey() []byte { return []byte("project:" + conf.JWTSecret) }
func playerSigningKey(secret string) []byte {
	if secret == "" {
		secret = conf.JWTSecret
	}
	return []byte("player:" + secret)
}

// SignProjectToken signs a stateless routing token identifying an authenticated project (GS/Gate/Admin).
func SignProjectToken(projectID, appKey, scope string, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = 2 * time.Hour
	}
	c := projectTokenClaims{
		Type:      TokenTypeProject,
		ProjectID: projectID,
		AppKey:    appKey,
		Scope:     scope,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(projectSigningKey())
}

// VerifyProjectToken verifies a project routing token and extracts the target project ID.
func VerifyProjectToken(token string) (string, string, string, error) {
	t, err := jwt.ParseWithClaims(token, &projectTokenClaims{}, func(*jwt.Token) (interface{}, error) {
		return projectSigningKey(), nil
	})
	if err != nil {
		return "", "", "", err
	}
	c, ok := t.Claims.(*projectTokenClaims)
	if !ok || !t.Valid || c.Type != TokenTypeProject || c.ProjectID == "" {
		return "", "", "", errors.New("invalid project token")
	}
	return c.ProjectID, c.AppKey, c.Scope, nil
}

// Sign signs a UID using the default global secret (backward compatible).
func Sign(uid uint64) (string, error) {
	return SignProject(uid, "", conf.JWTSecret, 24*time.Hour)
}

// Verify verifies a token using the default global secret (backward compatible).
func Verify(token string) (uint64, error) {
	uid, _, err := VerifyProject(token, conf.JWTSecret)
	return uid, err
}

// SignProject signs a player UID bound to a specific project using that project's isolated secret.
func SignProject(uid uint64, projectID, secret string, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	c := claims{
		Type:      TokenTypePlayer,
		UID:       uid,
		ProjectID: projectID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(playerSigningKey(secret))
}

// VerifyProject verifies a player JWT token with that project's isolated secret.
func VerifyProject(token, secret string) (uint64, string, error) {
	t, err := jwt.ParseWithClaims(token, &claims{}, func(*jwt.Token) (interface{}, error) {
		return playerSigningKey(secret), nil
	})
	if err != nil {
		return 0, "", err
	}
	c, ok := t.Claims.(*claims)
	if !ok || !t.Valid || c.Type != TokenTypePlayer || c.UID == 0 {
		return 0, "", errors.New("invalid player token")
	}
	return c.UID, c.ProjectID, nil
}

// SignHTTPRequest computes the HMAC-SHA256 signature for server-to-server HTTP requests.
func SignHTTPRequest(secret, method, path, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(method))
	mac.Write([]byte("\n"))
	mac.Write([]byte(path))
	mac.Write([]byte("\n"))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("\n"))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyHTTPRequest verifies the timestamp freshness (within 5 minutes) and HMAC-SHA256 signature.
func VerifyHTTPRequest(secret, method, path, timestamp, signature string, body []byte) error {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return errors.New("invalid timestamp")
	}
	diff := time.Now().Unix() - ts
	if diff < -300 || diff > 300 {
		return errors.New("timestamp expired")
	}
	expected := SignHTTPRequest(secret, method, path, timestamp, body)
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}
