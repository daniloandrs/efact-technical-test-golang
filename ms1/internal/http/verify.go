package http

import (
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"

	"efact/ms1/internal/crypto"
	"efact/ms1/internal/documents"
)

type verifyRequest struct {
	Document  documents.DocumentVerifySign `json:"document"`
	Signature string                       `json:"signature"`
}

func (h *Handler) VerifyDocument(w http.ResponseWriter, r *http.Request) {
	if h.publicKey == nil {
		writeErr(w, http.StatusInternalServerError, "public key not configured")
		return
	}

	var req verifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.Signature == "" {
		writeErr(w, http.StatusBadRequest, "signature is required")
		return
	}

	body := documents.DocumentVerifySign{
		DocumentID:      req.Document.DocumentID,
		UUID:            req.Document.UUID,
		RucEmisor:       req.Document.RucEmisor,
		RucReceptor:     req.Document.RucReceptor,
		TotalWithoutTax: req.Document.TotalWithoutTax,
		IgvTotal:        req.Document.IgvTotal,
		Total:           req.Document.Total,
		Items:           req.Document.Items,
	}
	docBytes, err := crypto.MarshalCanonical(body)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cannot serialize document")
		return
	}
	fmt.Println("*************** start VerifyDocument *************************")
	fmt.Println(string(docBytes))

	if err := crypto.VerifySignature(h.publicKey, docBytes, req.Signature); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"valid":  false,
			"reason": err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"valid": true})
}

func withPublicKey(h *Handler, pk *rsa.PublicKey) *Handler {
	h.publicKey = pk
	return h
}
