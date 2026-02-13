package validator

import (
	"efact/ms1/internal/documents"
	decimalutil "efact/ms1/internal/utils"
	"encoding/json"
	"net/http"
	"regexp"
	"time"

	"github.com/google/uuid"
)

type ReqErr struct {
	Status  int
	Message string
}

func (e ReqErr) Error() string { return e.Message }

func DecodeCreateRequest(r *http.Request) (documents.CreateDocumentRequest, error) {
	var req documents.CreateDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return req, ReqErr{Status: http.StatusBadRequest, Message: "invalid json"}
	}
	return req, nil
}

func ValidateCreateRequest(req documents.CreateDocumentRequest) error {
	var docIDRegex = regexp.MustCompile(`^[A-Z]{4}-\d{9}$`)
	if !docIDRegex.MatchString(req.DocumentID) {
		return ReqErr{Status: http.StatusBadRequest, Message: "documentId format must be ABCD-012345678"}
	}

	if req.RucEmisor == "" || req.RucReceptor == "" {
		return ReqErr{Status: http.StatusBadRequest, Message: "rucEmisor and rucReceptor are required"}
	}

	if len(req.Items) == 0 {
		return ReqErr{Status: http.StatusBadRequest, Message: "items must not be empty"}
	}

	if decimalutil.IsNegative(req.TotalWithoutTax) || decimalutil.IsNegative(req.IgvTotal) ||
		decimalutil.IsNegative(req.Total) {
		return ReqErr{Status: http.StatusBadRequest, Message: "totals must be >= 0"}
	}

	for i := range req.Items {
		if err := ValidateItem(req.Items[i]); err != nil {
			return err
		}
	}

	return nil
}

func ValidateItem(it documents.Item) error {
	if decimalutil.IsNegative(it.UnitPrice) ||
		decimalutil.IsNegative(it.Quantity) ||
		decimalutil.IsNegative(it.TotalPrice) ||
		decimalutil.IsNegative(it.IgvTotal) {
		return ReqErr{Status: http.StatusBadRequest, Message: "item amounts must be >= 0"}
	}

	if it.Description == "" {
		return ReqErr{Status: http.StatusBadRequest, Message: "item description is required"}
	}

	return nil
}

func NewDocumentFromRequest(req documents.CreateDocumentRequest, now time.Time) documents.Document {
	return documents.Document{
		UUID:            uuid.NewString(),
		DocumentID:      req.DocumentID,
		RucEmisor:       req.RucEmisor,
		RucReceptor:     req.RucReceptor,
		IssuedAt:        req.IssuedAt,
		TotalWithoutTax: req.TotalWithoutTax,
		IgvTotal:        req.IgvTotal,
		Total:           req.Total,
		Items:           req.Items,
		Validation:      documents.Validation{},
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}
