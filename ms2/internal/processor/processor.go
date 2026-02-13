package processor

import (
	"context"
	"log"
	"time"

	"efact/ms2/internal/crypto"
	"efact/ms2/internal/db"
	"efact/ms2/internal/documents"
	"efact/ms2/internal/logic"
)

type Processor struct {
	repo   db.DocumentsRepository
	signer *crypto.Signer
}

func NewProcessor(privateKeyPath string, repo db.DocumentsRepository) (*Processor, error) {
	signer, err := crypto.NewSigner(privateKeyPath)
	if err != nil {
		return nil, err
	}
	return &Processor{repo: repo, signer: signer}, nil
}

type DocumentCreatedEvent struct {
	UUID       string `json:"uuid"`
	DocumentID string `json:"documentId"`
}

func (p *Processor) Handle(ctx context.Context, e DocumentCreatedEvent) (permanent bool, err error) {
	doc, err := p.repo.GetByUUID(ctx, e.UUID)
	if err != nil {
		log.Printf("MS2: mongo get failed uuid=%s err=%v", e.UUID, err)
		return false, err
	}

	outcome := logic.ValidateIGV(doc)
	now := time.Now().UTC()

	if !outcome.Valid {
		v := documents.Validation{
			ValidatedAt: &now,
			Status:      "Invalido",
			Signature:   "",
		}
		if err := p.repo.UpdateValidationByUUID(ctx, e.UUID, v); err != nil {
			return false, err
		}
		log.Printf("MS2: validated INVALID uuid=%s documentId=%s reason=%s", e.UUID, e.DocumentID, outcome.Reason)
		return true, nil
	}

	sig, err := p.signer.SignDocumentOriginal(doc)
	if err != nil {
		log.Printf("MS2: sign failed uuid=%s err=%v", e.UUID, err)
		return false, err
	}

	v := documents.Validation{
		ValidatedAt: &now,
		Status:      "Valido",
		Signature:   sig,
	}
	if err := p.repo.UpdateValidationByUUID(ctx, e.UUID, v); err != nil {
		return false, err
	}

	log.Printf("MS2: validated OK + signed uuid=%s documentId=%s", e.UUID, e.DocumentID)
	return true, nil
}
