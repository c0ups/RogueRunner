package crypto

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"roguerunner/pkg/types"
)

// GenerateKeyPair generates a new 2048-bit RSA key pair
func GenerateKeyPair() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
}

// PublicKeyToXML converts an RSA public key to XML format (as expected by GitHub)
func PublicKeyToXML(pub *rsa.PublicKey) string {
	modulus := base64.StdEncoding.EncodeToString(pub.N.Bytes())
	exponent := base64.StdEncoding.EncodeToString(bigIntToBytes(pub.E))

	return fmt.Sprintf("<RSAKeyValue><Modulus>%s</Modulus><Exponent>%s</Exponent></RSAKeyValue>",
		modulus, exponent)
}

// ExtractXMLValue extracts a value from XML by tag name
func ExtractXMLValue(xml, tag string) string {
	start := fmt.Sprintf("<%s>", tag)
	end := fmt.Sprintf("</%s>", tag)
	startIdx := indexOf(xml, start)
	endIdx := indexOf(xml, end)
	if startIdx == -1 || endIdx == -1 {
		return ""
	}
	return xml[startIdx+len(start) : endIdx]
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func bigIntToBytes(i int) []byte {
	if i == 0 {
		return []byte{0}
	}

	var result []byte
	for i > 0 {
		result = append([]byte{byte(i & 0xff)}, result...)
		i >>= 8
	}
	return result
}

// SavePrivateKey saves the RSA private key to a file
func SavePrivateKey(key *rsa.PrivateKey, path string) error {
	params := &types.RSAParametersJSON{
		D:        base64.StdEncoding.EncodeToString(key.D.Bytes()),
		Exponent: base64.StdEncoding.EncodeToString(bigIntToBytes(key.PublicKey.E)),
		Modulus:  base64.StdEncoding.EncodeToString(key.PublicKey.N.Bytes()),
		P:        base64.StdEncoding.EncodeToString(key.Primes[0].Bytes()),
		Q:        base64.StdEncoding.EncodeToString(key.Primes[1].Bytes()),
		DP:       base64.StdEncoding.EncodeToString(key.Precomputed.Dp.Bytes()),
		DQ:       base64.StdEncoding.EncodeToString(key.Precomputed.Dq.Bytes()),
		InverseQ: base64.StdEncoding.EncodeToString(key.Precomputed.Qinv.Bytes()),
	}

	data, err := json.MarshalIndent(params, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

// LoadPrivateKey loads an RSA private key from a file
func LoadPrivateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var params types.RSAParametersJSON
	if err := json.Unmarshal(data, &params); err != nil {
		return nil, err
	}

	return paramsToPrivateKey(&params)
}

// LoadPrivateKeyParams loads RSA parameters from a file
func LoadPrivateKeyParams(path string) (*types.RSAParametersJSON, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var params types.RSAParametersJSON
	if err := json.Unmarshal(data, &params); err != nil {
		return nil, err
	}

	return &params, nil
}

// paramsToPrivateKey converts RSA parameters JSON to an rsa.PrivateKey
func paramsToPrivateKey(params *types.RSAParametersJSON) (*rsa.PrivateKey, error) {
	// Decode base64 values
	dBytes, err := base64.StdEncoding.DecodeString(params.D)
	if err != nil {
		return nil, fmt.Errorf("failed to decode D: %w", err)
	}
	nBytes, err := base64.StdEncoding.DecodeString(params.Modulus)
	if err != nil {
		return nil, fmt.Errorf("failed to decode Modulus: %w", err)
	}
	eBytes, err := base64.StdEncoding.DecodeString(params.Exponent)
	if err != nil {
		return nil, fmt.Errorf("failed to decode Exponent: %w", err)
	}
	pBytes, err := base64.StdEncoding.DecodeString(params.P)
	if err != nil {
		return nil, fmt.Errorf("failed to decode P: %w", err)
	}
	qBytes, err := base64.StdEncoding.DecodeString(params.Q)
	if err != nil {
		return nil, fmt.Errorf("failed to decode Q: %w", err)
	}

	// Convert to big.Int
	d := new(big.Int).SetBytes(dBytes)
	n := new(big.Int).SetBytes(nBytes)
	p := new(big.Int).SetBytes(pBytes)
	q := new(big.Int).SetBytes(qBytes)

	// Convert exponent bytes to int
	e := 0
	for _, b := range eBytes {
		e = e<<8 + int(b)
	}

	key := &rsa.PrivateKey{
		PublicKey: rsa.PublicKey{
			N: n,
			E: e,
		},
		D:      d,
		Primes: []*big.Int{p, q},
	}

	// Precompute for efficiency
	key.Precompute()

	return key, nil
}

// CreateClientAssertion creates a signed JWT for OAuth client credentials flow
// This is used to exchange the RSA-signed JWT for an access token
// Uses PS256 (RSA-PSS with SHA-256) as required by GitHub Actions
func CreateClientAssertion(privateKey *rsa.PrivateKey, clientID, authURL string) (string, error) {
	// JWT Header - must use PS256 (RSA-PSS)
	header := map[string]string{
		"alg": "PS256",
		"typ": "JWT",
	}
	headerJSON, _ := json.Marshal(header)
	headerB64 := base64URLEncode(headerJSON)

	// JWT Payload (claims)
	now := time.Now().Unix()
	claims := map[string]interface{}{
		"sub": clientID,
		"iss": clientID,
		"aud": authURL,
		"nbf": now,
		"exp": now + 300, // 5 minutes
		"jti": generateUUID(),
	}
	claimsJSON, _ := json.Marshal(claims)
	claimsB64 := base64URLEncode(claimsJSON)

	// Create signature input
	signatureInput := headerB64 + "." + claimsB64

	// Sign with RSA-PSS (PS256)
	hashed := sha256.Sum256([]byte(signatureInput))
	signature, err := rsa.SignPSS(rand.Reader, privateKey, crypto.SHA256, hashed[:], &rsa.PSSOptions{
		SaltLength: rsa.PSSSaltLengthEqualsHash,
	})
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}
	signatureB64 := base64URLEncode(signature)

	return signatureInput + "." + signatureB64, nil
}

// generateUUID generates a simple UUID v4
func generateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4
	b[8] = (b[8] & 0x3f) | 0x80 // Variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// base64URLEncode encodes data using base64url encoding (no padding)
func base64URLEncode(data []byte) string {
	encoded := base64.StdEncoding.EncodeToString(data)
	// Convert to base64url: replace + with -, / with _, remove padding
	encoded = strings.ReplaceAll(encoded, "+", "-")
	encoded = strings.ReplaceAll(encoded, "/", "_")
	encoded = strings.TrimRight(encoded, "=")
	return encoded
}
