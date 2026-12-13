package internal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gogu-x/platform/store"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

const dbTimeout = 5 * time.Second

func bg() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), dbTimeout)
}

// Repository defines isolated persistence operations for a single project.
type Repository interface {
	Init(projectID, defaultName string) error
	GetSnapshot(projectID string) (*store.ProjectSnapshot, error)
	GetMeta(projectID string) (*store.ProjectMeta, error)
	SaveMeta(meta *store.ProjectMeta) error

	UpsertChannel(ch store.ChannelConfig, createOnly bool) error
	GetChannel(code string) (*store.ChannelConfig, error)
	CreateAccount(channelCode, acc, openID, nickname, password string, sid uint32, channel int, white bool, clientInfo *store.ClientInfo) (*store.Account, store.ErrCode, error)
	FindAccount(channelCode, acc string, sid uint32) (*store.Account, error)
	GetAccountByUID(uid uint64) (*store.Account, error)
	MarkAccountLogin(uid uint64, online bool, stamp string) error
	GetServerAccounts(channelCode, acc string) ([]store.ServerAccountItem, error)
	ListServers() ([]store.Server, error)
	LookupAccounts(*LookupReq) ([]AccountRef, error)
	SyncZone(store.Server) error
	BulkUpdateAccounts(uids []uint64, action store.Operation) (int, error)
	SimulateLogin(uid uint64) (string, error)
	AppendLoginEvent(ev store.LoginEvent) error
	AppendAuditLog(entry store.AuditLog) error
	SaveOrder(order store.Order) error
	QueryOrder(orderID string) (*store.Order, error)
	DeliverOrder(orderID, channelOrderID string) store.ErrCode
}

// MongoRepository implements per-project isolated persistence on a dedicated MongoDB database.
type MongoRepository struct {
	db        *mongo.Database
	projectID string
}

func NewMongoRepository(db *mongo.Database, projectID string) *MongoRepository {
	return &MongoRepository{db: db, projectID: projectID}
}

func (r *MongoRepository) Init(projectID, defaultName string) error {
	ctx, cancel := bg()
	defer cancel()

	accounts := r.db.Collection(store.ColAccounts)
	if _, err := accounts.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "channel_code", Value: 1}, {Key: "account", Value: 1}, {Key: "server_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return err
	}
	_, _ = accounts.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "uid", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if _, err := store.SeedUIDCounter(ctx, r.db); err != nil {
		return err
	}

	var meta store.ProjectMeta
	err := r.db.Collection(store.ColMeta).FindOne(ctx, bson.M{"_id": projectID}).Decode(&meta)
	if errors.Is(err, mongo.ErrNoDocuments) {
		defMeta := store.DefaultProjectMeta(projectID, defaultName)
		_, _ = r.db.Collection(store.ColMeta).InsertOne(ctx, defMeta)
	}
	return nil
}

func (r *MongoRepository) GetMeta(projectID string) (*store.ProjectMeta, error) {
	ctx, cancel := bg()
	defer cancel()
	var meta store.ProjectMeta
	err := r.db.Collection(store.ColMeta).FindOne(ctx, bson.M{"_id": projectID}).Decode(&meta)
	if errors.Is(err, mongo.ErrNoDocuments) {
		defMeta := store.DefaultProjectMeta(projectID, projectID)
		_, _ = r.db.Collection(store.ColMeta).InsertOne(ctx, defMeta)
		return &defMeta, nil
	}
	if err != nil {
		return nil, err
	}
	if meta.Auth.IPWhitelist == nil {
		meta.Auth.IPWhitelist = []string{}
	}
	return &meta, nil
}

func (r *MongoRepository) SaveMeta(meta *store.ProjectMeta) error {
	ctx, cancel := bg()
	defer cancel()
	_, err := r.db.Collection(store.ColMeta).ReplaceOne(ctx, bson.M{"_id": meta.ID}, meta, options.Replace().SetUpsert(true))
	return err
}

func (r *MongoRepository) listServers(ctx context.Context) ([]store.Server, error) {
	cur, err := r.db.Collection(store.ColServers).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	res := make([]store.Server, 0)
	if err := cur.All(ctx, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func (r *MongoRepository) GetSnapshot(projectID string) (*store.ProjectSnapshot, error) {
	meta, err := r.GetMeta(projectID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := bg()
	defer cancel()

	servers, err := r.listServers(ctx)
	if err != nil {
		return nil, err
	}

	channels := make([]store.ChannelConfig, 0)
	if cur, err := r.db.Collection(store.ColChannels).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})); err == nil {
		_ = cur.All(ctx, &channels)
		cur.Close(ctx)
	}
	for i := range channels {
		if channels[i].Extras == nil {
			channels[i].Extras = []store.ChannelExtra{}
		}
	}

	accounts := make([]store.Account, 0)
	if cur, err := r.db.Collection(store.ColAccounts).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "uid", Value: -1}}).SetLimit(500)); err == nil {
		_ = cur.All(ctx, &accounts)
		cur.Close(ctx)
	}

	events := make([]store.LoginEvent, 0)
	if cur, err := r.db.Collection(store.ColLoginEvents).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(200)); err == nil {
		_ = cur.All(ctx, &events)
		cur.Close(ctx)
	}

	logs := make([]store.AuditLog, 0)
	if cur, err := r.db.Collection(store.ColAuditLogs).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(200)); err == nil {
		_ = cur.All(ctx, &logs)
		cur.Close(ctx)
	}

	return &store.ProjectSnapshot{
		ID: meta.ID, Name: meta.Name, Color: meta.Color, Enabled: meta.Enabled,
		Login: meta.Login, Rule: meta.Rule, Auth: meta.Auth,
		ChannelConfigs: channels, Servers: servers, Accounts: accounts, Events: events, Log: logs,
	}, nil
}

func (r *MongoRepository) UpsertChannel(ch store.ChannelConfig, createOnly bool) error {
	ctx, cancel := bg()
	defer cancel()
	if createOnly {
		_, err := r.db.Collection(store.ColChannels).InsertOne(ctx, ch)
		if mongo.IsDuplicateKeyError(err) {
			return fmt.Errorf("%w: channel %s", ErrAlreadyExists, ch.Code)
		}
		return err
	}
	result, err := r.db.Collection(store.ColChannels).ReplaceOne(ctx, bson.M{"_id": ch.Code}, ch)
	if err == nil && result.MatchedCount == 0 {
		return ErrNotFound
	}
	return err
}

func (r *MongoRepository) GetChannel(code string) (*store.ChannelConfig, error) {
	ctx, cancel := bg()
	defer cancel()
	var ch store.ChannelConfig
	err := r.db.Collection(store.ColChannels).FindOne(ctx, bson.M{"_id": code}).Decode(&ch)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if ch.Extras == nil {
		ch.Extras = []store.ChannelExtra{}
	}
	return &ch, nil
}

func (r *MongoRepository) ListServers() ([]store.Server, error) {
	ctx, cancel := bg()
	defer cancel()
	return r.listServers(ctx)
}

func applyChannelFilter(filter bson.M, channelCode string) string {
	ch := store.NormalizeChannelCode(channelCode)
	if ch == store.DefaultChannelCode {
		filter["$or"] = []bson.M{
			{"channel_code": store.DefaultChannelCode},
			{"channel_code": ""},
			{"channel_code": bson.M{"$exists": false}},
		}
	} else {
		filter["channel_code"] = ch
	}
	return ch
}

func (r *MongoRepository) CreateAccount(channelCode, acc, openID, nickname, password string, sid uint32, channel int, white bool, clientInfo *store.ClientInfo) (*store.Account, store.ErrCode, error) {
	ctx, cancel := bg()
	defer cancel()
	if sid == 0 || acc == "" {
		return nil, store.ErrCodeParam, fmt.Errorf("%w: account and server_id are required", ErrInvalidParam)
	}
	dupFilter := bson.M{"account": acc, "server_id": sid}
	channelCode = applyChannelFilter(dupFilter, channelCode)
	var existing store.Account
	err := r.db.Collection(store.ColAccounts).FindOne(ctx, dupFilter).Decode(&existing)
	if err == nil {
		return nil, store.ErrCodeUsernameExists, fmt.Errorf("%w: account %s", ErrAlreadyExists, acc)
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, store.ErrCodeInternal, err
	}
	var hash string
	if password != "" {
		b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
		if err != nil {
			return nil, store.ErrCodeInternal, err
		}
		hash = string(b)
	}
	uid, err := store.NextUID(ctx, r.db)
	if err != nil {
		return nil, store.ErrCodeInternal, err
	}
	if nickname == "" {
		nickname = acc
	}
	newAcc := &store.Account{
		ID: bson.NewObjectID(), Account: acc, PasswordHash: hash, Nickname: nickname,
		UID: uid, CreatedAt: time.Now(), ServerId: sid, Channel: channel,
		ChannelCode: channelCode, OpenID: openID, White: white, ClientInfo: clientInfo,
		LastLogin: store.FormatStamp(time.Now()),
	}
	if _, err := r.db.Collection(store.ColAccounts).InsertOne(ctx, newAcc); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return nil, store.ErrCodeUsernameExists, fmt.Errorf("%w: account %s", ErrAlreadyExists, acc)
		}
		return nil, store.ErrCodeInternal, err
	}
	return newAcc, store.ErrCodeOK, nil
}

func (r *MongoRepository) FindAccount(channelCode, acc string, sid uint32) (*store.Account, error) {
	ctx, cancel := bg()
	defer cancel()
	filter := bson.M{"account": acc, "server_id": sid}
	applyChannelFilter(filter, channelCode)
	var found store.Account
	err := r.db.Collection(store.ColAccounts).FindOne(ctx, filter).Decode(&found)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	found.ChannelCode = store.NormalizeChannelCode(found.ChannelCode)
	return &found, nil
}

func (r *MongoRepository) GetAccountByUID(uid uint64) (*store.Account, error) {
	ctx, cancel := bg()
	defer cancel()
	var found store.Account
	err := r.db.Collection(store.ColAccounts).FindOne(ctx, bson.M{"uid": uid}).Decode(&found)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &found, nil
}

func (r *MongoRepository) MarkAccountLogin(uid uint64, online bool, stamp string) error {
	ctx, cancel := bg()
	defer cancel()
	_, err := r.db.Collection(store.ColAccounts).UpdateOne(ctx, bson.M{"uid": uid}, bson.M{"$set": bson.M{"online": online, "last_login": stamp}})
	return err
}

func (r *MongoRepository) GetServerAccounts(channelCode, acc string) ([]store.ServerAccountItem, error) {
	ctx, cancel := bg()
	defer cancel()
	filter := bson.M{"account": acc}
	applyChannelFilter(filter, channelCode)
	cur, err := r.db.Collection(store.ColAccounts).Find(ctx, filter,
		options.Find().SetProjection(bson.M{"server_id": 1, "uid": 1}).SetSort(bson.D{{Key: "server_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := make([]store.ServerAccountItem, 0)
	for cur.Next(ctx) {
		var a store.Account
		if err := cur.Decode(&a); err != nil {
			return nil, err
		}
		out = append(out, store.ServerAccountItem{ServerID: a.ServerId, UID: a.UID})
	}
	return out, cur.Err()
}

func (r *MongoRepository) BulkUpdateAccounts(uids []uint64, action store.Operation) (int, error) {
	ctx, cancel := bg()
	defer cancel()
	update := bson.M{}
	switch action {
	case store.OpWhitelistAdd:
		update["white"] = true
	case store.OpWhitelistRemove:
		update["white"] = false
	case store.OpLoginBlock:
		update["blocked"] = true
		update["online"] = false
	case store.OpLoginUnblock:
		update["blocked"] = false
	case store.OpForceOffline:
		update["online"] = false
	default:
		return 0, fmt.Errorf("%w: unknown action %s", ErrInvalidParam, action)
	}
	res, err := r.db.Collection(store.ColAccounts).UpdateMany(ctx, bson.M{"uid": bson.M{"$in": uids}}, bson.M{"$set": update})
	if err != nil {
		return 0, err
	}
	return int(res.MatchedCount), nil
}

func (r *MongoRepository) SimulateLogin(uid uint64) (string, error) {
	ctx, cancel := bg()
	defer cancel()
	var found store.Account
	if err := r.db.Collection(store.ColAccounts).FindOne(ctx, bson.M{"uid": uid}).Decode(&found); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return "", ErrNotFound
		}
		return "", err
	}
	meta, err := r.GetMeta(r.projectID)
	if err != nil {
		return "", err
	}
	servers, _ := r.listServers(ctx)
	why := CheckDenied(meta, servers, &found)
	result := store.ResultLoginSuccess
	if why != "" {
		result = why
	}
	now := store.FormatStamp(time.Now())
	_, _ = r.db.Collection(store.ColAccounts).UpdateOne(ctx, bson.M{"uid": uid}, bson.M{"$set": bson.M{"online": why == "", "last_login": now}})
	_ = r.AppendLoginEvent(store.LoginEvent{
		Time: now, UID: found.UID, SID: found.ServerId, Account: found.Account, Channel: found.Channel, Result: result,
	})
	return result, nil
}

func (r *MongoRepository) AppendLoginEvent(ev store.LoginEvent) error {
	ctx, cancel := bg()
	defer cancel()
	_, err := r.db.Collection(store.ColLoginEvents).InsertOne(ctx, ev)
	return err
}

func (r *MongoRepository) AppendAuditLog(entry store.AuditLog) error {
	ctx, cancel := bg()
	defer cancel()
	_, err := r.db.Collection(store.ColAuditLogs).InsertOne(ctx, entry)
	return err
}

func (r *MongoRepository) SaveOrder(order store.Order) error {
	ctx, cancel := bg()
	defer cancel()
	if order.ID.IsZero() {
		order.ID = bson.NewObjectID()
	}
	_, err := r.db.Collection(store.ColOrders).InsertOne(ctx, order)
	return err
}

func (r *MongoRepository) QueryOrder(orderID string) (*store.Order, error) {
	ctx, cancel := bg()
	defer cancel()
	var o store.Order
	err := r.db.Collection(store.ColOrders).FindOne(ctx, bson.M{"order_id": orderID}).Decode(&o)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *MongoRepository) DeliverOrder(orderID, channelOrderID string) store.ErrCode {
	ctx, cancel := bg()
	defer cancel()
	set := bson.M{"status": store.OrderStatusPaid, "updated_at": time.Now()}
	if channelOrderID != "" {
		set["channel_order_id"] = channelOrderID
	}
	res, err := r.db.Collection(store.ColOrders).UpdateOne(ctx, bson.M{"order_id": orderID}, bson.M{"$set": set})
	if err != nil {
		return store.ErrCodeInternal
	}
	if res.MatchedCount == 0 {
		return store.ErrCodeOrderNotFound
	}
	return store.ErrCodeOK
}
