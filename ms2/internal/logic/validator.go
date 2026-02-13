package logic

import (
	"efact/ms2/internal/documents"
	"errors"
	"math/big"
	"strings"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ValidationOutcome struct {
	Valid  bool
	Reason string
}

var (
	igvRateRat = mustRat("0.18")
	epsRat     = mustRat("0.01")
)

func ValidateIGV(doc documents.Document) ValidationOutcome {
	if len(doc.Items) == 0 {
		return ValidationOutcome{Valid: false, Reason: "items empty"}
	}

	docBase, err := dec128ToRat(doc.TotalWithoutTax)
	if err != nil {
		return ValidationOutcome{Valid: false, Reason: "invalid totalWithoutTax"}
	}
	docIgv, err := dec128ToRat(doc.IgvTotal)
	if err != nil {
		return ValidationOutcome{Valid: false, Reason: "invalid igvTotal"}
	}
	docTotal, err := dec128ToRat(doc.Total)
	if err != nil {
		return ValidationOutcome{Valid: false, Reason: "invalid total"}
	}

	sumBase := new(big.Rat)
	sumIgv := new(big.Rat)

	for i, it := range doc.Items {
		unitPrice, err := dec128ToRat(it.UnitPrice)
		if err != nil {
			return ValidationOutcome{Valid: false, Reason: "invalid unitPrice at index " + itoa(i)}
		}
		qty, err := dec128ToRat(it.Quantity)
		if err != nil {
			return ValidationOutcome{Valid: false, Reason: "invalid quantity at index " + itoa(i)}
		}
		totalPrice, err := dec128ToRat(it.TotalPrice)
		if err != nil {
			return ValidationOutcome{Valid: false, Reason: "invalid totalPrice at index " + itoa(i)}
		}
		itemIgv, err := dec128ToRat(it.IgvTotal)
		if err != nil {
			return ValidationOutcome{Valid: false, Reason: "invalid igvTotal at index " + itoa(i)}
		}

		if unitPrice.Sign() < 0 {
			return ValidationOutcome{Valid: false, Reason: "unitPrice must be >= 0 at index " + itoa(i)}
		}
		if qty.Sign() <= 0 {
			return ValidationOutcome{Valid: false, Reason: "quantity must be > 0 at index " + itoa(i)}
		}
		if totalPrice.Sign() < 0 {
			return ValidationOutcome{Valid: false, Reason: "totalPrice must be >= 0 at index " + itoa(i)}
		}
		if itemIgv.Sign() < 0 {
			return ValidationOutcome{Valid: false, Reason: "igvTotal must be >= 0 at index " + itoa(i)}
		}

		base := round2Rat(new(big.Rat).Mul(unitPrice, qty))
		igv := round2Rat(new(big.Rat).Mul(base, igvRateRat))

		if !closeEnoughRat(totalPrice, base) {
			return ValidationOutcome{Valid: false, Reason: "item totalPrice mismatch at index " + itoa(i)}
		}
		if !closeEnoughRat(itemIgv, igv) {
			return ValidationOutcome{Valid: false, Reason: "item igvTotal mismatch at index " + itoa(i)}
		}

		sumBase.Add(sumBase, base)
		sumIgv.Add(sumIgv, igv)
	}

	sumBase = round2Rat(sumBase)
	sumIgv = round2Rat(sumIgv)
	sumTotal := round2Rat(new(big.Rat).Add(sumBase, sumIgv))

	if !closeEnoughRat(docBase, sumBase) {
		return ValidationOutcome{Valid: false, Reason: "totalWithoutTax mismatch"}
	}
	if !closeEnoughRat(docIgv, sumIgv) {
		return ValidationOutcome{Valid: false, Reason: "igvTotal mismatch"}
	}
	if !closeEnoughRat(docTotal, sumTotal) {
		return ValidationOutcome{Valid: false, Reason: "total mismatch"}
	}

	return ValidationOutcome{Valid: true}
}

/* ---------------- helpers ---------------- */

func closeEnoughRat(a, b *big.Rat) bool {
	diff := new(big.Rat).Sub(a, b)
	diff.Abs(diff)
	return diff.Cmp(epsRat) <= 0
}

// round2Rat redondea a 2 decimales, half-up (0.005 => 0.01).
func round2Rat(x *big.Rat) *big.Rat {
	// scaled = x * 100
	scaled := new(big.Rat).Mul(x, big.NewRat(100, 1))

	num := new(big.Int).Set(scaled.Num())
	den := new(big.Int).Set(scaled.Denom())

	q, r := new(big.Int), new(big.Int)
	q.QuoRem(num, den, r) // trunc hacia cero

	absR := new(big.Int).Abs(r)
	absDen := new(big.Int).Abs(den)
	twoAbsR := new(big.Int).Lsh(absR, 1) // 2*|r|

	// half-up: si 2*|r| >= |den| => alejarse de cero
	if twoAbsR.Cmp(absDen) >= 0 {
		if scaled.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}

	return new(big.Rat).SetFrac(q, big.NewInt(100))
}

func dec128ToRat(d primitive.Decimal128) (*big.Rat, error) {
	s := strings.TrimSpace(d.String())
	if s == "" {
		return nil, errors.New("empty decimal128")
	}

	// Si viene en notación científica, normalizamos (Rat no siempre la acepta)
	if strings.ContainsAny(s, "eE") {
		f, _, err := big.ParseFloat(s, 10, 256, big.ToNearestEven)
		if err != nil {
			return nil, err
		}
		s = f.Text('f', -1)
	}

	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return nil, errors.New("invalid decimal128: " + d.String())
	}
	return r, nil
}

func mustRat(s string) *big.Rat {
	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		panic("invalid rat const: " + s)
	}
	return r
}

func itoa(n int) string {
	const digits = "0123456789"
	if n == 0 {
		return "0"
	}
	out := ""
	for n > 0 {
		out = string(digits[n%10]) + out
		n /= 10
	}
	return out
}

// import (
// 	"efact/ms2/internal/documents"

// 	"github.com/shopspring/decimal"
// )

// var (
// 	igvRate = decimal.RequireFromString("0.18")
// 	eps     = decimal.RequireFromString("0.01")
// )

// type ValidationOutcome struct {
// 	Valid  bool
// 	Reason string
// }

// func round2(d decimal.Decimal) decimal.Decimal {
// 	return d.Round(2)
// }

// func closeEnough(a, b decimal.Decimal) bool {
// 	diff := a.Sub(b).Abs()
// 	return diff.LessThanOrEqual(eps)
// }

// func ValidateIGV(doc documents.Document) ValidationOutcome {
// 	if len(doc.Items) == 0 {
// 		return ValidationOutcome{Valid: false, Reason: "items empty"}
// 	}

// 	sumBase := decimal.Zero
// 	sumIgv := decimal.Zero

// 	for i, it := range doc.Items {
// 		base := round2(it.UnitPrice.Mul(it.Quantity))
// 		igv := round2(base.Mul(igvRate))

// 		if !closeEnough(it.TotalPrice, base) {
// 			return ValidationOutcome{Valid: false, Reason: "item totalPrice mismatch at index " + itoa(i)}
// 		}
// 		if !closeEnough(it.IgvTotal, igv) {
// 			return ValidationOutcome{Valid: false, Reason: "item igvTotal mismatch at index " + itoa(i)}
// 		}

// 		sumBase = sumBase.Add(base)
// 		sumIgv = sumIgv.Add(igv)
// 	}

// 	sumBase = round2(sumBase)
// 	sumIgv = round2(sumIgv)
// 	sumTotal := round2(sumBase.Add(sumIgv))

// 	if !closeEnough(doc.TotalWithoutTax, sumBase) {
// 		return ValidationOutcome{Valid: false, Reason: "totalWithoutTax mismatch"}
// 	}
// 	if !closeEnough(doc.IgvTotal, sumIgv) {
// 		return ValidationOutcome{Valid: false, Reason: "igvTotal mismatch"}
// 	}
// 	if !closeEnough(doc.Total, sumTotal) {
// 		return ValidationOutcome{Valid: false, Reason: "total mismatch"}
// 	}

// 	return ValidationOutcome{Valid: true}
// }

// func itoa(n int) string {
// 	const digits = "0123456789"
// 	if n == 0 {
// 		return "0"
// 	}
// 	out := ""
// 	for n > 0 {
// 		out = string(digits[n%10]) + out
// 		n /= 10
// 	}
// 	return out
// }
