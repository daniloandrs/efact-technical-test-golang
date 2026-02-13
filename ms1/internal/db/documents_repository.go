package db

import (
	"context"
	"errors"
	"time"

	"efact/ms1/internal/documents"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrNotFound = errors.New("not found")

type DocumentsRepository interface {
	Create(ctx context.Context, doc documents.Document) (documents.Document, error)
	List(ctx context.Context, limit int64) ([]documents.Document, error)
	GetByUUID(ctx context.Context, uuid string) (documents.Document, error)
	UpdateByUUID(ctx context.Context, uuid string, update documents.Document) (documents.Document, error)
	DeleteByUUID(ctx context.Context, uuid string) error
}

type mongoDocumentsRepo struct {
	coll *mongo.Collection
}

func NewDocumentsRepository(client *mongo.Client, dbName string) DocumentsRepository {
	return &mongoDocumentsRepo{
		coll: client.Database(dbName).Collection("documents"),
	}
}

func (r *mongoDocumentsRepo) Create(ctx context.Context, doc documents.Document) (documents.Document, error) {
	_, err := r.coll.InsertOne(ctx, doc)
	return doc, err
}

func (r *mongoDocumentsRepo) List(ctx context.Context, limit int64) ([]documents.Document, error) {
	cur, err := r.coll.Find(ctx, bson.M{}, options.Find().SetLimit(limit))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var out []documents.Document
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *mongoDocumentsRepo) GetByUUID(ctx context.Context, uuid string) (documents.Document, error) {
	var doc documents.Document
	err := r.coll.FindOne(ctx, bson.M{"uuid": uuid}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return documents.Document{}, ErrNotFound
	}
	return doc, err
}

func (r *mongoDocumentsRepo) UpdateByUUID(ctx context.Context, uuid string, update documents.Document) (documents.Document, error) {
	update.UpdatedAt = time.Now().UTC()

	set := bson.M{
		"rucEmisor":       update.RucEmisor,
		"rucReceptor":     update.RucReceptor,
		"issuedAt":        update.IssuedAt,
		"totalWithoutTax": update.TotalWithoutTax,
		"igvTotal":        update.IgvTotal,
		"total":           update.Total,
		"items":           update.Items,
		"updatedAt":       update.UpdatedAt,
	}

	res := r.coll.FindOneAndUpdate(
		ctx,
		bson.M{"uuid": uuid},
		bson.M{"$set": set},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	var doc documents.Document
	err := res.Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return documents.Document{}, ErrNotFound
	}
	return doc, err
}

func (r *mongoDocumentsRepo) DeleteByUUID(ctx context.Context, uuid string) error {
	res, err := r.coll.DeleteOne(ctx, bson.M{"uuid": uuid})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
