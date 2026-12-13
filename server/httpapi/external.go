package httpapi

import (
	"github.com/gogu-x/platform/httpapi/internal"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type (
	Server              = internal.Server
	DirectoryPayload    = internal.DirectoryPayload
	DirectoryRepository = internal.DirectoryRepository
)

func NewActor(addr string, dirRepo DirectoryRepository) *Server {
	return internal.NewServer(addr, dirRepo)
}

func NewMongoDirectoryStore(client *mongo.Client) DirectoryRepository {
	return internal.NewMongoDirectoryRepository(client)
}
