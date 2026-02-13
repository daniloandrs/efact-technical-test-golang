package crypto

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"

	"efact/ms2/internal/documents"
)

type Signer struct {
	priv *rsa.PrivateKey
}

func NewSigner(privateKeyPath string) (*Signer, error) {
	b, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(b)
	if block == nil {
		return nil, errors.New("invalid PEM private key")
	}

	var priv any
	if pk, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		priv = pk
	} else if pk, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		priv = pk
	} else {
		return nil, errors.New("unable to parse private key (PKCS1/PKCS8)")
	}

	rsaPriv, ok := priv.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not RSA")
	}
	return &Signer{priv: rsaPriv}, nil
}

func (s *Signer) SignDocumentOriginal(doc documents.Document) (string, error) {
	sign := documents.DocumentToSign{
		DocumentID:      doc.DocumentID,
		UUID:            doc.UUID,
		RucEmisor:       doc.RucEmisor,
		RucReceptor:     doc.RucReceptor,
		TotalWithoutTax: doc.TotalWithoutTax,
		IgvTotal:        doc.IgvTotal,
		Total:           doc.Total,
		Items:           doc.Items,
	}
	b, err := json.Marshal(sign)
	if err != nil {
		return "", err
	}
	fmt.Println("*************** start SignDocumentOriginal *************************")
	fmt.Println(string(b))
	h := sha256.Sum256(b)
	sig, err := rsa.SignPKCS1v15(rand.Reader, s.priv, crypto.SHA256, h[:])
	if err != nil {
		return "", err
	}
	fmt.Println(base64.StdEncoding.EncodeToString(sig))
	fmt.Println("*************** end SignDocumentOriginal *************************")

	return base64.StdEncoding.EncodeToString(sig), nil
}
