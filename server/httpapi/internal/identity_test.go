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

func TestOpsTicketExchange(t *testing.T) {
	srv := NewServer("", NewMemoryDirectoryRepository())
	h := srv.identity
	h.accounts["reader"] = administrator{Username: "reader", Permissions: []string{"hosts.view"}}
	root := h.issue(grant{User: "reader", App: "center", Deadline: time.Now().Add(time.Hour)})
	router := srv.Handler()
	type reply struct {
		Code, Token string
		CenterURL   string `json:"center_url"`
		User        administrator
	}
	call := func(path, key, body, origin string, want int) reply {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/sso/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s got %d want %d", path, w.Code, want)
		}
		var r reply
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
				t.Fatal(err)
			}
		}
		return r
	}
	const target = `{"app":"ops","project":""}`
	const center = "https://center.example:8443"
	call("ticket", root, `{"app":"ops","project":"G1"}`, center, 403)
	code := call("ticket", root, target, center, 200).Code
	call("exchange", code, `{"app":"gmt","project":"G1"}`, "", 401)
	ex := call("exchange", code, target, "https://ops.example", 200)
	if ex.CenterURL != center || ex.Token == "" || ex.User.Username != "reader" {
		t.Fatal("OPS exchange must return the issuing center origin and an OPS session")
	}
	call("exchange", code, target, "", 401)
	v := call("verify", ex.Token, target, "", 200)
	if v.CenterURL != "" || len(v.User.Permissions) != 1 || v.User.Permissions[0] != "hosts.view" {
		t.Fatal("unexpected OPS identity")
	}
	for _, origin := range []string{"", "null", "javascript:alert(1)", "https://user@example.org", "https://example.org/other", "https://example.org?next=other"} {
		code := call("ticket", root, `{"app":"ops","center_url":"https://other.example"}`, origin, 200).Code
		if call("exchange", code, target, "", 200).CenterURL != "" {
			t.Errorf("accepted invalid center origin %q", origin)
		}
	}
	call("logout", root, "{}", center, 204)
	call("verify", ex.Token, target, "", 401)
}

func TestDirectoryOpsLinks(t *testing.T) {
	srv := NewServer("", NewMemoryDirectoryRepository())
	router := srv.Handler()
	access := func(u administrator, method, body string, want int) DirectoryPayload {
		t.Helper()
		srv.identity.accounts[u.Username] = u
		token := srv.identity.issue(grant{User: u.Username, App: "center", Deadline: time.Now().Add(time.Hour)})
		req := httptest.NewRequest(method, "/api/v1/directory", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s got %d want %d", method, w.Code, want)
		}
		var d DirectoryPayload
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
				t.Fatal(err)
			}
		}
		return d
	}
	admin := administrator{Username: "admin", Admin: true}
	ops := administrator{Username: "ops", Permissions: []string{"hosts.view"}}
	pf := administrator{Username: "pf", PF: []string{"G1"}}
	const payload = `{"projects":[
		{"id":"G1","category":"game","accountUrl":"https://pf.example","links":[
			{"kind":"ops","label":"运维","url":"https://ops.example"},
			{"label":"文档","url":"https://docs.example"}]},
		{"id":"TOOLS","category":"ops","links":[
			{"label":"OPS","url":"https://plain.example"},
			{"kind":"ops","label":"生产","url":"https://ops.example"}]}]}`
	access(admin, "PUT", payload, 200)
	access(ops, "PUT", payload, 403)
	view := access(ops, "GET", "", 200).Projects
	if len(view) != 2 || len(view[0].Links) != 1 || view[0].Links[0].Kind != "ops" || view[0].AccountURL != "" || len(view[1].Links) != 2 {
		t.Fatal("OPS-only user should see the OPS link but no other game entries")
	}
	view = access(pf, "GET", "", 200).Projects
	if len(view) != 2 || len(view[0].Links) != 1 || view[0].Links[0].Label != "文档" || len(view[1].Links) != 1 || view[1].Links[0].Kind != "" {
		t.Fatal("PF user should only see ordinary links and PF entries")
	}
	view = access(admin, "GET", "", 200).Projects
	if len(view) != 2 || len(view[0].Links) != 2 || len(view[1].Links) != 2 || view[1].Links[1].Kind != "ops" {
		t.Fatal("filtering must not change the stored directory")
	}
}
