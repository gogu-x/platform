package project

import (
	"github.com/gogu-x/platform/project/internal"
	"github.com/gogu-x/platform/store"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ErrNotFound      = internal.ErrNotFound
	ErrAlreadyExists = internal.ErrAlreadyExists
	ErrInvalidParam  = internal.ErrInvalidParam
)

type (
	LookupReq         = internal.LookupReq
	SyncZoneReq       = internal.SyncZoneReq
	Repository        = internal.Repository
	RepoFactory       = internal.RepoFactory
	RegistryActor     = internal.RegistryActor
	ProjectActor      = internal.ProjectActor
	ResolveProjectReq = internal.ResolveProjectReq
	GetSnapshotReq    = internal.GetSnapshotReq
	GetMetaReq        = internal.GetMetaReq
	UpdateAuthReq     = internal.UpdateAuthReq
	RotateSecretReq   = internal.RotateSecretReq

	UpsertChannelReq     = internal.UpsertChannelReq
	GetChannelReq        = internal.GetChannelReq
	UpdateLoginMethodReq = internal.UpdateLoginMethodReq
	UpdateRuleReq        = internal.UpdateRuleReq
	CreateAccountReq     = internal.CreateAccountReq
	CreateAccountResp    = internal.CreateAccountResp
	LoginReq             = internal.LoginReq
	LoginResp            = internal.LoginResp
	VerifyTokenReq       = internal.VerifyTokenReq
	VerifyTokenResp      = internal.VerifyTokenResp
	GetServerAccountsReq = internal.GetServerAccountsReq
	BulkAccountsReq      = internal.BulkAccountsReq
	SimulateLoginReq     = internal.SimulateLoginReq
	CreateOrderReq       = internal.CreateOrderReq
	CreateOrderResp      = internal.CreateOrderResp
	QueryOrderReq        = internal.QueryOrderReq
	DeliverOrderReq      = internal.DeliverOrderReq
)

// NewRegistryActor creates the platform multi-project actor registry.
func NewRegistryActor(factory RepoFactory) *RegistryActor {
	return internal.NewRegistryActor(factory)
}

// MongoRepoFactory binds each project actor to its own isolated MongoDB database (platform_<id>).
func MongoRepoFactory(client *mongo.Client) RepoFactory {
	return func(projectID string) Repository {
		return internal.NewMongoRepository(client.Database(store.ProjectDBName(projectID)), projectID)
	}
}

// MemoryRepoFactory binds each project actor to an isolated in-memory repository for tests.
func MemoryRepoFactory() RepoFactory {
	return func(_ string) Repository {
		return internal.NewMemoryRepository()
	}
}
