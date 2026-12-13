package internal

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gogu-x/platform/store"
	"golang.org/x/crypto/bcrypt"
)

func TestAdminBootstrap(t *testing.T) {
	h := newIdentity()
	writes := 0
	h.save = func(_ context.Context, u administrator, create bool) error {
		if !create || !u.Admin || u.Username != "owner" {
			t.Fatal("unexpected administrator")
		}
		writes++
		return nil
	}
	ctx := context.Background()
	if h.bootstrap(ctx, "owner", "") == nil || h.bootstrap(ctx, "!", "test-password-only") == nil {
		t.Fatal("invalid credentials accepted")
	}
	if err := h.bootstrap(ctx, "owner", "test-password-only"); err != nil {
		t.Fatal(err)
	}
	if err := h.bootstrap(ctx, "another", "changed-password"); err != nil || writes != 1 {
		t.Fatal("existing admin overwritten")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(h.accounts["owner"].Hash), []byte("test-password-only")); err != nil {
		t.Fatal(err)
	}
}

func TestCenterPermissionsAndDisable(t *testing.T) {
	dir := NewMemoryDirectoryRepository()
	if err := dir.Save(&DirectoryPayload{Projects: []store.DirectoryProject{{ID: "T1", Category: "game"}, {ID: "T2", Category: "game"}}}); err != nil {
		t.Fatal(err)
	}
	srv := NewServer("", dir)
	h := srv.identity
	h.accounts["root"] = administrator{Username: "root", Admin: true}
	admin := h.issue(grant{User: "root", App: "center", Deadline: time.Now().Add(time.Hour)})
	router := srv.Handler()
	call := func(method, path, key, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/sso/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s got %d want %d", path, w.Code, status)
		}
		var data struct{ Token, Code string }
		json.Unmarshal(w.Body.Bytes(), &data)
		if data.Code != "" {
			return data.Code
		}
		return data.Token
	}
	const creds = `{"username":"viewer","password":"temporary-test-pass"}`
	call("POST", "users", admin, `{"username":"viewer","password":"temporary-test-pass","pf":["T1"],"approvers":["T2"]}`, 200)
	user := call("POST", "login", "", creds, 200)
	call("GET", "users", user, "", 403)
	call("POST", "ticket", user, `{"app":"ops"}`, 403)
	call("POST", "ticket", user, `{"app":"pf","project":"T2"}`, 403)
	const target = `{"app":"gmt","project":"T2"}`
	code := call("POST", "ticket", user, target, 200)
	call("POST", "exchange", code, `{"app":"gmt","project":"T1"}`, 401)
	token := call("POST", "exchange", code, target, 200)
	call("POST", "verify", token, target, 200)
	call("PUT", "users/viewer", admin, `{"username":"viewer","disabled":true}`, 200)
	call("POST", "verify", token, target, 401)
	call("GET", "me", user, "", 401)
	call("POST", "login", "", creds, 401)
}
