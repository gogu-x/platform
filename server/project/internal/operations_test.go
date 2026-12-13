package internal

import (
	"errors"
	"testing"

	"github.com/gogu-x/platform/store"
)

func TestOperationCodes(t *testing.T) {
	r := NewMemoryRepository()
	if err := r.Init("test", "test"); err != nil {
		t.Fatal(err)
	}
	p := &ProjectActor{projectID: "test", repo: r}
	r.accounts[7] = &store.Account{UID: 7, Online: true}
	bulk := func(op store.Operation) {
		t.Helper()
		n, err := p.onBulkAccounts(&BulkAccountsReq{UIDs: []uint64{7}, Action: op, Reason: "test"})
		if err != nil || n != 1 || r.logs[0].Type != op || r.logs[0].Target != "1" || r.logs[0].Reason != "test" {
			t.Fatalf("bulk %s: %v, %v", op, n, err)
		}
	}
	bulk(store.OpForceOffline)
	bulk(store.OpWhitelistAdd)
	if r.accounts[7].Online || !r.accounts[7].White {
		t.Fatal("incorrect account flags")
	}
	bulk(store.OpWhitelistRemove)
	bulk(store.OpLoginBlock)
	if r.accounts[7].White || CheckDenied(&r.meta, nil, r.accounts[7]) != store.ResultAccountBlocked {
		t.Fatal("missing account_blocked result")
	}
	bulk(store.OpLoginUnblock)
	if r.accounts[7].Blocked {
		t.Fatal("account still blocked")
	}
	if _, err := p.onBulkAccounts(&BulkAccountsReq{Action: store.OpSecretRotate}); !errors.Is(err, ErrInvalidParam) || len(r.logs) != 5 {
		t.Fatal("invalid operation accepted or logged")
	}
	if _, err := p.onUpdateLoginMethod(&UpdateLoginMethodReq{Index: store.LoginWeChat, On: true}); err != nil {
		t.Fatal(err)
	}
	if e := r.logs[0]; e.Type != store.OpLoginMethodUpdate || e.Params["enabled"] != true || e.Target != "2" {
		t.Fatalf("bad login audit: %+v", e)
	}
	if _, err := p.onUpdateRule(&UpdateRuleReq{Rule: 99}); !errors.Is(err, ErrInvalidParam) {
		t.Fatal("invalid login rule accepted")
	}
}
