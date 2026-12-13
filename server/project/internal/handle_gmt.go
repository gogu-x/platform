package internal

import (
	"slices"
	"strings"

	"github.com/gogu-x/platform/store"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// LookupReq 仅允许指定 UID 或完整账号。
type LookupReq struct {
	UIDs    []uint64 `json:"uids"`
	Account string   `json:"account"`
	SID     uint32   `json:"sid"`
}

// AccountRef 只返回角色寻址所需的账号信息。
type AccountRef struct {
	UID     uint64 `json:"uid" bson:"uid"`
	SID     uint32 `json:"sid" bson:"server_id"`
	Account string `json:"account" bson:"account"`
	Last    string `json:"last" bson:"last_login"`
}
type SyncZoneReq struct{ Zone store.Server }

// onLookup 禁止无条件查询和混合条件。
func (p *ProjectActor) onLookup(msg any) (any, error) {
	q := msg.(*LookupReq)
	q.Account = strings.TrimSpace(q.Account)
	if (q.Account == "") == (len(q.UIDs) == 0) || len(q.Account) > 128 || len(q.UIDs) > 500 || slices.Contains(q.UIDs, 0) {
		return nil, ErrInvalidParam
	}
	return p.repo.LookupAccounts(q)
}

// onSyncZone 更新本项目的登录准入副本。
func (p *ProjectActor) onSyncZone(msg any) (any, error) {
	z := msg.(*SyncZoneReq).Zone
	if z.ID == 0 || z.Version < 1 || z.Name == "" || z.Endpoint == "" || z.Rule != nil && (*z.Rule < 0 || *z.Rule > 2) {
		return nil, ErrInvalidParam
	}
	return nil, p.repo.SyncZone(z)
}

// LookupAccounts 按精确条件限定投影，不加载密码及第三方登录信息。
func (r *MongoRepository) LookupAccounts(q *LookupReq) ([]AccountRef, error) {
	ctx, cancel := bg()
	defer cancel()
	filter := bson.M{"account": q.Account}
	if len(q.UIDs) > 0 {
		filter = bson.M{"uid": bson.M{"$in": q.UIDs}}
	}
	if q.SID != 0 {
		filter["server_id"] = q.SID
	}
	opts := options.Find().SetProjection(bson.M{"_id": 0, "uid": 1, "server_id": 1, "account": 1, "last_login": 1}).SetLimit(500)
	cur, err := r.db.Collection(store.ColAccounts).Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	rows := []AccountRef{}
	err = cur.All(ctx, &rows)
	return rows, err
}

// SyncZone 仅接收不低于当前版本的准入信息，重试可重复写入。
func (r *MongoRepository) SyncZone(z store.Server) error {
	ctx, cancel := bg()
	defer cancel()
	filter := bson.M{"_id": z.ID, "$or": bson.A{bson.M{"version": bson.M{"$lte": z.Version}}, bson.M{"version": bson.M{"$exists": false}}}}
	_, err := r.db.Collection(store.ColServers).ReplaceOne(ctx, filter, z, options.Replace().SetUpsert(true))
	return err
}

// LookupAccounts 按项目内 UID 或完整账号查询。
func (m *MemoryRepository) LookupAccounts(q *LookupReq) ([]AccountRef, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []AccountRef{}
	for _, a := range m.accounts {
		if q.SID != 0 && a.ServerId != q.SID {
			continue
		}
		if q.Account != "" && q.Account == a.Account || slices.Contains(q.UIDs, a.UID) {
			out = append(out, AccountRef{a.UID, a.ServerId, a.Account, a.LastLogin})
		}
	}
	return out, nil
}

// SyncZone 更新内存中的准入副本。
func (m *MemoryRepository) SyncZone(z store.Server) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.servers[z.ID].Version > z.Version {
		return ErrInvalidParam
	}
	m.servers[z.ID] = z
	return nil
}
