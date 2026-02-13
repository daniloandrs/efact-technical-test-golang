package db

import (
	"context"
	"errors"
	"time"

	"efact/ms2/internal/documents"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrNotFound = errors.New("not found")

type DocumentsRepository interface {
	GetByUUID(ctx context.Context, uuid string) (documents.Document, error)
	UpdateValidationByUUID(ctx context.Context, uuid string, v documents.Validation) error
}

type mongoDocumentsRepo struct {
	coll *mongo.Collection
}

func NewDocumentsRepository(client *mongo.Client, dbName string) DocumentsRepository {
	return &mongoDocumentsRepo{
		coll: client.Database(dbName).Collection("documents"),
	}
}

func (r *mongoDocumentsRepo) GetByUUID(ctx context.Context, uuid string) (documents.Document, error) {
	var doc documents.Document
	err := r.coll.FindOne(ctx, bson.M{"uuid": uuid}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return documents.Document{}, ErrNotFound
	}
	return doc, err
}

func (r *mongoDocumentsRepo) UpdateValidationByUUID(ctx context.Context, uuid string, v documents.Validation) error {
	now := time.Now().UTC()

	set := bson.M{
		"validation.validatedAt": v.ValidatedAt,
		"validation.signature":   v.Signature,
		"validation.status":      v.Status,
		"updatedAt":              now,
	}

	res, err := r.coll.UpdateOne(ctx, bson.M{"uuid": uuid}, bson.M{"$set": set}, options.Update())
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
