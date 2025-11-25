package jwt

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"math/big"
)

// JWKS represents a JSON Web Key Set
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWK represents a JSON Web Key
type JWK struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// GenerateJWKS creates a JWKS from the public key
func (jm *JWTManager) GenerateJWKS() *JWKS {
	return &JWKS{
		Keys: []JWK{
			publicKeyToJWK(jm.publicKey, "default-key-1"),
		},
	}
}

func publicKeyToJWK(publicKey *rsa.PublicKey, kid string) JWK {
	return JWK{
		Kid: kid,
		Kty: "RSA",
		Alg: "RS256",
		Use: "sig",
		N:   base64.RawURLEncoding.EncodeToString(publicKey.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(publicKey.E)).Bytes()),
	}
}

// ParseJWKToPublicKey converts a JWK to an RSA public key
func ParseJWKToPublicKey(jwk JWK) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, err
	}

	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, err
	}

	n := new(big.Int).SetBytes(nBytes)
	e := new(big.Int).SetBytes(eBytes)

	publicKey := &rsa.PublicKey{
		N: n,
		E: int(e.Int64()),
	}

	// Basic validation
	if publicKey.N == nil {
		return nil, x509.ErrUnsupportedAlgorithm
	}
	if publicKey.E < 2 {
		return nil, x509.ErrUnsupportedAlgorithm
	}

	return publicKey, nil
}
