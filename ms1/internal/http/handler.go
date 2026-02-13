package http

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"efact/ms1/internal/db"
	"efact/ms1/internal/documents"
	"efact/ms1/internal/queue"
	"efact/ms1/internal/validator"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var docIDRegex = regexp.MustCompile(`^[A-Z]{4}-\d{9}$`)

type Handler struct {
	repo      db.DocumentsRepository
	pub       queue.Publisher
	publicKey *rsa.PublicKey
}

func NewHandler(repo db.DocumentsRepository, pub queue.Publisher, publicKey *rsa.PublicKey) *Handler {
	return &Handler{repo: repo, pub: pub, publicKey: publicKey}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/documents", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.List)
		r.Get("/{uuid}", h.GetByUUID)
		r.Put("/{uuid}", h.UpdateByUUID)
		r.Delete("/{uuid}", h.DeleteByUUID)
		r.Post("/verify", h.VerifyDocument)
	})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	req, err := validator.DecodeCreateRequest(r)
	if err != nil {
		WriteRequestError(w, err)
		return
	}

	if err := validator.ValidateCreateRequest(req); err != nil {
		WriteRequestError(w, err)
		return
	}

	now := time.Now().UTC()
	totalWithoutTax, err := primitive.ParseDecimal128(req.TotalWithoutTax.String())
	if err != nil {
		log.Fatalf("Error parsing decimal: %v", err)
	}

	doc := documents.Document{
		UUID:            uuid.NewString(),
		DocumentID:      req.DocumentID,
		RucEmisor:       req.RucEmisor,
		RucReceptor:     req.RucReceptor,
		IssuedAt:        now,
		TotalWithoutTax: totalWithoutTax,
		IgvTotal:        req.IgvTotal,
		Total:           req.Total,
		Items:           req.Items,
		Validation:      documents.Validation{},
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	ctx := withTimeout(r.Context())
	defer ctxCancel(ctx)

	created, err := h.repo.Create(ctx, doc)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "db error")
		return
	}

	if err := h.pub.PublishDocumentCreated(ctx, created.UUID, created.DocumentID); err != nil {
		writeJSON(w, http.StatusCreated, map[string]any{
			"document": created,
			"warning":  "created but failed to publish event",
		})
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit := int64(50)
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}

	ctx := withTimeout(r.Context())
	defer ctxCancel(ctx)

	docs, err := h.repo.List(ctx, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, docs)
}

func (h *Handler) GetByUUID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "uuid")

	ctx := withTimeout(r.Context())
	defer ctxCancel(ctx)

	doc, err := h.repo.GetByUUID(ctx, id)
	if err == db.ErrNotFound {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (h *Handler) UpdateByUUID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "uuid")

	var req documents.Document
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}

	ctx := withTimeout(r.Context())
	defer ctxCancel(ctx)

	updated, err := h.repo.UpdateByUUID(ctx, id, req)
	if err == db.ErrNotFound {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handler) DeleteByUUID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "uuid")

	ctx := withTimeout(r.Context())
	defer ctxCancel(ctx)

	err := h.repo.DeleteByUUID(ctx, id)
	if err == db.ErrNotFound {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "db error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func withTimeout(parent context.Context) context.Context {
	ctx, _ := context.WithTimeout(parent, 10*time.Second)
	return ctx
}
func ctxCancel(ctx context.Context) {}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
func WriteRequestError(w http.ResponseWriter, err error) {
	var re validator.ReqErr
	if errors.As(err, &re) {
		writeErr(w, re.Status, re.Message)
		return
	}
	writeErr(w, http.StatusBadRequest, err.Error())
}
