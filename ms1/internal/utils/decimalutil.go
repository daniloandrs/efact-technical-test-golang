package decimalutil

import (
	"math/big"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func ToBigFloat(d primitive.Decimal128) (*big.Float, error) {
	f, _, err := big.ParseFloat(d.String(), 10, 128, big.ToNearestEven)
	return f, err
}

func IsNegative(d primitive.Decimal128) bool {
	f, err := ToBigFloat(d)
	if err != nil {
		return false
	}
	return f.Sign() < 0
}

func Cmp(a, b primitive.Decimal128) (int, error) {
	af, err := ToBigFloat(a)
	if err != nil {
		return 0, err
	}
	bf, err := ToBigFloat(b)
	if err != nil {
		return 0, err
	}
	return af.Cmp(bf), nil
}
