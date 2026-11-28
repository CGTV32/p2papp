package cryptography

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"time"
)

type EncryptionPair struct {
	EncryptionType string
	PublicKey      *rsa.PublicKey
	PrivateKey     *rsa.PrivateKey
}

func GetRSAKeys() EncryptionPair {

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal("An error occured:\n", err)
	}

	keyPair := EncryptionPair{
		EncryptionType: "RSA2048",
		PublicKey:      &privKey.PublicKey,
		PrivateKey:     privKey,
	}

	return keyPair

}

func EncodePublicKeyToPEM(pubKey *rsa.PublicKey) ([]byte, error) {
	// marshal the public key into PKIX, ASN.1 DER form
	derBytes, err := x509.MarshalPKIXPublicKey(pubKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal public key: %w", err)
	}

	// wrap the DER bytes in a PEM block
	pemBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: derBytes,
	}

	// encode the PEM block to memory (or use pem.Encode for an io.Writer)
	return pem.EncodeToMemory(pemBlock), nil
}

func ParseRSAPubKeyFromPemStr(pubPEM []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pubPEM)
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	switch pub := pub.(type) {
	case *rsa.PublicKey:
		return pub, nil
	default:
		return nil, errors.New("key type is not RSA")
	}
}

func EncryptData(pubKey *rsa.PublicKey, data []byte, label []byte) []byte {
	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pubKey, data, label)
	if err != nil {
		log.Fatal("Error when encrypting data:\n", err)
	}

	return ciphertext
}

func DecryptData(privKey *rsa.PrivateKey, ciphertext []byte, label []byte) []byte {
	plaintext, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privKey, ciphertext, label)
	if err != nil {
		log.Fatal("Error when decrypting ciphertext:\n", err)
	}

	return plaintext
}

func GenerateSessionID(ip string, date string, clock string) (string, error) {
	payload := ip + date + clock

	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))

	return encoded, nil
}

func ExtractSessionID(sessionID string) (string, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(sessionID)
	if err != nil {
		return "", fmt.Errorf("invalid session ID encoding: %w", err)
	}

	fullText := string(decoded)

	const suffixLen = len("2006-01-02") + len("15:04")

	if len(fullText) <= suffixLen {
		return "", fmt.Errorf("decoded string is too short to contain an IP")
	}

	extractedIP := fullText[:len(fullText)-suffixLen]
	extractedDateTime := fullText[len(fullText)-suffixLen:]

	now := time.Now()

	for m := 0; m <= 5; m++ {
		pastTime := now.Add(-time.Duration(m) * time.Minute)

		expectedSuffix := pastTime.Format("2006-01-02") +
			pastTime.Format("15:04")

		if extractedDateTime == expectedSuffix {
			return extractedIP, nil
		}
	}

	return "", fmt.Errorf(
		"session ID expired or timestamp mismatch (got %s)",
		extractedDateTime,
	)
}
