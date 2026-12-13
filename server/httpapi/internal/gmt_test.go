package internal

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gogu-x/platform/def"
	"github.com/gogu-x/platform/project"
	"github.com/gogu-x/platform/store"
	"github.com/gogu-x/tree"
)

// TestGMTAccess 通过真实平台路由验证项目认证、精确查询与区服准入同步。
func TestGMTAccess(t *testing.T) {
	const id = "GMTTEST"
	repo := project.MemoryRepoFactory()(id)
	if err := repo.Init(id, id); err != nil {
		t.Fatal(err)
	}
	meta, err := repo.GetMeta(id)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = repo.CreateAccount("default", "tester", "private", "name", "password", 1, 0, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	reg := tree.SpawnOne(project.NewRegistryActor(func(string) project.Repository { return repo }))
	defer tree.Stop(reg)
	defer func() {
		if pid, ok := tree.Lookup(def.PlatformProjectActorName(id)); ok {
			tree.Stop(pid)
		}
	}()
	dir := NewMemoryDirectoryRepository()
	if err := dir.Save(&DirectoryPayload{Projects: []store.DirectoryProject{{ID: id}}}); err != nil {
		t.Fatal(err)
	}
	router := NewServer("", dir).Handler()
	token := ""
	call := func(method, path, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s got HTTP %d", path, w.Code)
		}
		return w.Body.String()
	}
	call("POST", "gmt/lookup", "{}", 401)
	call("POST", "project/handshake", `{"scope":"gmt","project_id":"GMTTEST"}`, 401)
	payload, _ := json.Marshal(map[string]string{"scope": "gmt", "project_id": id, "app_key": meta.Auth.AppKey, "app_secret": meta.Auth.AppSecret})
	var ack struct{ Token string }
	if err := json.Unmarshal([]byte(call("POST", "project/handshake", string(payload), 200)), &ack); err != nil {
		t.Fatal(err)
	}
	token = ack.Token
	call("GET", "admin/snapshot", "", 401)
	call("POST", "gmt/lookup", "{}", 400)
	v := call("POST", "gmt/lookup", `{"account":"tester"}`, 200)
	if !strings.Contains(v, "tester") || strings.Contains(v, "private") || strings.Contains(v, "password") {
		t.Fatal("unexpected lookup fields")
	}
	v = call("POST", "gmt/lookup", `{"uids":[10001],"sid":2}`, 200)
	if strings.Contains(v, "tester") {
		t.Fatal("wrong zone")
	}
	call("PUT", "gmt/servers", `{"id":1,"name":"One","endpoint":"test","version":2,"open":true}`, 200)
	call("PUT", "gmt/servers", `{"id":1,"name":"One","endpoint":"test","version":1,"open":false}`, 400)
	call("GET", "gmt/servers", "", 404)
	servers, err := repo.ListServers()
	if err != nil || len(servers) == 0 || !servers[0].Open {
		t.Fatal("zone not published")
	}
}

// TestAdminRequiresDirectoryProject 未登记项目不能初始化后台，项目移除后原令牌立即失效。
func TestAdminRequiresDirectoryProject(t *testing.T) {
	dir := NewMemoryDirectoryRepository()
	srv := NewServer("", dir)
	srv.identity.accounts["root"] = administrator{Username: "root", Admin: true}
	root := srv.identity.issue(grant{User: "root", App: "center", Deadline: time.Now().Add(time.Hour)})
	router := srv.Handler()
	request := func(method, path, body, token string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		r.Header.Set("X-Project-ID", "T1")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: HTTP %d, want %d", path, w.Code, want)
		}
		return w.Body.String()
	}
	const path = "project/handshake"
	const body = `{"scope":"admin","project_id":"T1","name":"ignored"}`
	request("POST", path, `{"scope":"admin"}`, "", 400)
	request("POST", path, body, "", 400)
	request("GET", "directory", "", "", 401)
	const target = `{"app":"pf","project":"T1"}`
	request("POST", "sso/ticket", target, root, 403)
	save := func(category string) {
		if err := dir.Save(&DirectoryPayload{Projects: []store.DirectoryProject{{ID: "T1", Name: "Test", Category: category}}}); err != nil {
			t.Fatal(err)
		}
	}
	save("ops")
	request("POST", "sso/ticket", target, root, 403)
	save("game")
	reg := tree.SpawnOne(project.NewRegistryActor(project.MemoryRepoFactory()))
	defer tree.Stop(reg)
	defer func() {
		if pid, ok := tree.Lookup(def.PlatformProjectActorName("T1")); ok {
			tree.Stop(pid)
		}
	}()
	var ack struct{ Token, Code string }
	json.Unmarshal([]byte(request("POST", "sso/ticket", target, root, 200)), &ack)
	request("POST", "sso/exchange", `{"app":"ops"}`, ack.Code, 401)
	json.Unmarshal([]byte(request("POST", "sso/exchange", target, ack.Code, 200)), &ack)
	request("POST", "sso/exchange", target, ack.Code, 401)
	request("GET", "admin/snapshot", "", root, 401)
	request("GET", "admin/snapshot", "", ack.Token, 200)
	if err := dir.Save(emptyDirectory()); err != nil {
		t.Fatal(err)
	}
	request("GET", "admin/snapshot", "", ack.Token, 403)
	save("game")
	request("POST", "sso/logout", "", root, 204)
	request("GET", "admin/snapshot", "", ack.Token, 401)
}
