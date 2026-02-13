package documents

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Validation struct {
	ValidatedAt *time.Time `json:"validatedAt,omitempty" bson:"validatedAt,omitempty"`
	Signature   string     `json:"signature,omitempty" bson:"signature,omitempty"`
	Status      string     `json:"status,omitempty" bson:"status,omitempty"`
}

type Item struct {
	Description string               `json:"description" bson:"description"`
	UnitPrice   primitive.Decimal128 `json:"unitPrice" bson:"unitPrice"`
	Quantity    primitive.Decimal128 `json:"quantity" bson:"quantity"`
	TotalPrice  primitive.Decimal128 `json:"totalPrice" bson:"totalPrice"`
	IgvTotal    primitive.Decimal128 `json:"igvTotal" bson:"igvTotal"`
}

type Document struct {
	ID              primitive.ObjectID   `json:"-" bson:"_id,omitempty"`
	UUID            string               `json:"uuid" bson:"uuid"`
	DocumentID      string               `json:"documentId" bson:"documentId"`
	RucEmisor       string               `json:"rucEmisor" bson:"rucEmisor"`
	RucReceptor     string               `json:"rucReceptor" bson:"rucReceptor"`
	IssuedAt        time.Time            `json:"issuedAt" bson:"issuedAt"`
	TotalWithoutTax primitive.Decimal128 `json:"totalWithoutTax" bson:"totalWithoutTax"`
	IgvTotal        primitive.Decimal128 `json:"igvTotal" bson:"igvTotal"`
	Total           primitive.Decimal128 `json:"total" bson:"total"`
	Items           []Item               `json:"items" bson:"items"`
	Validation      Validation           `json:"validation,omitempty" bson:"validation,omitempty"`
	CreatedAt       time.Time            `json:"createdAt" bson:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt" bson:"updatedAt"`
}

type CreateDocumentRequest struct {
	DocumentID      string               `json:"documentId"`
	RucEmisor       string               `json:"rucEmisor"`
	RucReceptor     string               `json:"rucReceptor"`
	IssuedAt        time.Time            `json:"issuedAt"`
	TotalWithoutTax primitive.Decimal128 `json:"totalWithoutTax"`
	IgvTotal        primitive.Decimal128 `json:"igvTotal"`
	Total           primitive.Decimal128 `json:"total"`
	Items           []Item               `json:"items"`
}

type DocumentVerifySign struct {
	DocumentID      string               `json:"documentId"`
	UUID            string               `json:"uuid"`
	RucEmisor       string               `json:"rucEmisor"`
	RucReceptor     string               `json:"rucReceptor"`
	TotalWithoutTax primitive.Decimal128 `json:"totalWithoutTax"`
	IgvTotal        primitive.Decimal128 `json:"igvTotal"`
	Total           primitive.Decimal128 `json:"total"`
	Items           []Item               `json:"items"`
}
