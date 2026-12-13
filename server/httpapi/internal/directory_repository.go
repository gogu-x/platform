package internal

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/gogu-x/platform/store"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DirectoryPayload struct {
	Categories []store.DirectoryCategory `json:"categories"`
	Projects   []store.DirectoryProject  `json:"projects"`
}

type DirectoryRepository interface {
	Load() (*DirectoryPayload, error)
	Save(payload *DirectoryPayload) error
}

func emptyDirectory() *DirectoryPayload {
	return &DirectoryPayload{
		Categories: []store.DirectoryCategory{},
		Projects:   []store.DirectoryProject{},
	}
}

func normalizeDirectory(p *DirectoryPayload) *DirectoryPayload {
	if p == nil {
		return emptyDirectory()
	}
	out := &DirectoryPayload{
		Categories: p.Categories,
		Projects:   p.Projects,
	}
	if out.Categories == nil {
		out.Categories = []store.DirectoryCategory{}
	}
	if out.Projects == nil {
		out.Projects = []store.DirectoryProject{}
	}
	return out
}

type MongoDirectoryRepository struct {
	db *mongo.Database
}

func NewMongoDirectoryRepository(client *mongo.Client) *MongoDirectoryRepository {
	return &MongoDirectoryRepository{db: client.Database("platform_directory")}
}

func (s *MongoDirectoryRepository) Load() (*DirectoryPayload, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var doc store.DirectoryDoc
	err := s.db.Collection("directory").FindOne(ctx, bson.M{"_id": "default"}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return emptyDirectory(), nil
	}
	if err != nil {
		return nil, err
	}
	return normalizeDirectory(&DirectoryPayload{Categories: doc.Categories, Projects: doc.Projects}), nil
}

func (s *MongoDirectoryRepository) Save(payload *DirectoryPayload) error {
	clean := normalizeDirectory(payload)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	doc := bson.M{
		"_id":        "default",
		"categories": clean.Categories,
		"projects":   clean.Projects,
	}
	_, err := s.db.Collection("directory").ReplaceOne(ctx, bson.M{"_id": "default"}, doc, options.Replace().SetUpsert(true))
	return err
}

type MemoryDirectoryRepository struct {
	mu   sync.RWMutex
	data *DirectoryPayload
}

func NewMemoryDirectoryRepository() *MemoryDirectoryRepository {
	return &MemoryDirectoryRepository{data: emptyDirectory()}
}

func (s *MemoryDirectoryRepository) Load() (*DirectoryPayload, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return normalizeDirectory(s.data), nil
}

func (s *MemoryDirectoryRepository) Save(payload *DirectoryPayload) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = normalizeDirectory(payload)
	return nil
}
