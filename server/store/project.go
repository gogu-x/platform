package store

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	ColMeta        = "meta"
	ColServers     = "servers"
	ColChannels    = "channels"
	ColLoginEvents = "login_events"
	ColAuditLogs   = "audit_logs"

	// Directory collections stored in the separate platform_directory metadata DB.
	ColDirectoryProjects   = "projects"
	ColDirectoryCategories = "categories"
)

var validProjectIDRe = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{0,23}$`)

// NormalizeProjectID validates and normalizes a project ID to uppercase.
func NormalizeProjectID(raw string) (string, error) {
	id := strings.ToUpper(strings.TrimSpace(raw))
	if !validProjectIDRe.MatchString(id) {
		return "", fmt.Errorf("invalid project id: %q", raw)
	}
	return id, nil
}

const DefaultChannelCode = "default"

// CanonicalChannelCode preserves empty values for registration and configuration validation.
func CanonicalChannelCode(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// NormalizeChannelCode applies the request fallback for clients without a channel.
func NormalizeChannelCode(raw string) string {
	code := CanonicalChannelCode(raw)
	if code == "" {
		return DefaultChannelCode
	}
	return code
}

// ProjectDBName returns the isolated MongoDB database name for a single project.
func ProjectDBName(projectID string) string {
	return "platform_" + strings.ToLower(projectID)
}

type ProjectAuth struct {
	AppKey                 string   `bson:"app_key"                  json:"appKey"`
	AppSecret              string   `bson:"app_secret"               json:"appSecret"`
	SignAlgo               string   `bson:"sign_algo"                json:"signAlgo"`
	TokenTTL               int      `bson:"token_ttl"                json:"tokenTtl"`
	RequirePlatformAccount bool     `bson:"require_platform_account" json:"requirePlatformAccount"`
	LoginEndpoint          string   `bson:"login_endpoint"           json:"loginEndpoint"`
	VerifyEndpoint         string   `bson:"verify_endpoint"          json:"verifyEndpoint"`
	CallbackURL            string   `bson:"callback_url"             json:"callbackUrl"`
	IPWhitelist            []string `bson:"ip_whitelist"             json:"ipWhitelist"`
	SecretUpdatedAt        string   `bson:"secret_updated_at"        json:"secretUpdatedAt"`
}

type ProjectMeta struct {
	ID       string      `bson:"_id"     json:"id"`
	Name     string      `bson:"name"    json:"name"`
	Color    int         `bson:"color"   json:"color"`
	Enabled  bool        `bson:"enabled" json:"enabled"`
	Login    []bool      `bson:"login"   json:"login"`
	LegacyWX string      `bson:"wx,omitempty" json:"-"`
	Rule     int         `bson:"rule"    json:"rule"`
	Auth     ProjectAuth `bson:"auth"    json:"auth"`
}

type Server struct {
	Version  int64  `json:"version" bson:"version"`
	ID       uint32 `bson:"_id"      json:"id"`
	Name     string `bson:"name"     json:"name"`
	Endpoint string `bson:"endpoint" json:"endpoint"`
	Open     bool   `bson:"open"     json:"open"`
	Test     bool   `bson:"test"     json:"test"`
	Rule     *int   `bson:"rule"     json:"rule"`
}

type ChannelExtra struct {
	Key   string `bson:"key"   json:"key"`
	Value string `bson:"value" json:"value"`
}

type ChannelConfig struct {
	Code       string         `bson:"_id"         json:"code"`
	Name       string         `bson:"name"        json:"name"`
	Platform   string         `bson:"platform"    json:"platform"`
	Enabled    bool           `bson:"enabled"     json:"enabled"`
	Version    string         `bson:"version"     json:"version"`
	MinVersion string         `bson:"min_version" json:"minVersion"`
	CDNURL     string         `bson:"cdn_url"     json:"cdnUrl"`
	UpdateURL  string         `bson:"update_url"  json:"updateUrl"`
	ReviewMode bool           `bson:"review_mode" json:"reviewMode"`
	Extras     []ChannelExtra `bson:"extras"      json:"extras"`
	UpdatedAt  string         `bson:"updated_at"  json:"updatedAt"`
}

type LoginEvent struct {
	ClientInfo  *ClientInfo `json:"client_info,omitempty" bson:"client_info,omitempty"`
	Time        string      `bson:"time"                   json:"time"`
	UID         uint64      `bson:"uid"                    json:"uid"`
	SID         uint32      `bson:"sid"                    json:"sid"`
	Account     string      `bson:"account"                json:"account"`
	Channel     int         `bson:"channel"                json:"channel"`
	ChannelCode string      `bson:"channel_code,omitempty" json:"channelCode"`
	Result      string      `bson:"result"                 json:"result"`
}

type AuditLog struct {
	Params map[string]any `bson:"params,omitempty" json:"params,omitempty"`
	Time   string         `bson:"time"   json:"time"`
	Type   Operation      `bson:"type"   json:"type"`
	Target string         `bson:"target" json:"target"`
	Detail string         `bson:"detail" json:"detail"`
	Reason string         `bson:"reason" json:"reason"`
}

type ProjectSnapshot struct {
	ProviderCodes []string `json:"providerCodes"`
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Color         int      `json:"color"`
	Enabled       bool     `json:"enabled"`
	Login         []bool   `json:"login"`

	Rule           int             `json:"rule"`
	Auth           ProjectAuth     `json:"auth"`
	ChannelConfigs []ChannelConfig `json:"channelConfigs"`
	Servers        []Server        `json:"servers"`
	Accounts       []Account       `json:"accounts"`
	Events         []LoginEvent    `json:"events"`
	Log            []AuditLog      `json:"log"`
}

type DirectoryLink struct {
	Label string `bson:"label" json:"label"`
	URL   string `bson:"url"   json:"url"`
	Kind  string `bson:"kind,omitempty" json:"kind,omitempty"`
}

type DirectoryProject struct {
	ID         string          `bson:"_id"         json:"id"`
	Name       string          `bson:"name"        json:"name"`
	Category   string          `bson:"category"    json:"category"`
	Color      int             `bson:"color"       json:"color"`
	AccountURL string          `bson:"account_url" json:"accountUrl"`
	GMTURL     string          `bson:"gmt_url"     json:"gmtUrl"`
	Links      []DirectoryLink `bson:"links"       json:"links"`
}

type DirectoryCategory struct {
	ID     string `bson:"_id"    json:"id"`
	Name   string `bson:"name"   json:"name"`
	Custom bool   `bson:"custom" json:"custom,omitempty"`
}

// RandomHex generates a cryptographically random hex string of n bytes.
func RandomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// FormatStamp formats a timestamp as "MM-DD HH:MM:SS" matching the console display.
func FormatStamp(t time.Time) string {
	return t.Format("01-02 15:04:05")
}

// DefaultProjectMeta builds an isolated initial configuration for a project.
func DefaultProjectMeta(projectID, name string) ProjectMeta {
	slug := strings.ToLower(projectID)
	if name == "" {
		name = projectID
	}
	return ProjectMeta{
		ID:      projectID,
		Name:    name,
		Color:   0,
		Enabled: true,
		Login:   []bool{true, true, false},

		Rule: 0,
		Auth: ProjectAuth{
			AppKey:                 "ak_" + slug + "_" + RandomHex(6),
			AppSecret:              "sk_" + slug + "_" + RandomHex(12),
			SignAlgo:               "HMAC-SHA256",
			TokenTTL:               300,
			RequirePlatformAccount: true,
			LoginEndpoint:          "http://127.0.0.1:7000/api/v1/auth/login",
			VerifyEndpoint:         "http://127.0.0.1:7000/api/v1/auth/verify",
			CallbackURL:            "",
			IPWhitelist:            []string{},
			SecretUpdatedAt:        FormatStamp(time.Now()),
		},
	}
}
