package crypto

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
)

// KeyPairIdentity implements VoterIdentity using elliptic curve key pairs
type KeyPairIdentity struct {
	privateKey *big.Int
	publicKey  Point
	identifier string
}

// NewKeyPairIdentity creates a new key pair based identity
func NewKeyPairIdentity() (*KeyPairIdentity, error) {
	privateKey, publicKey, err := GenerateKeyPair()
	if err != nil {
		return nil, err
	}

	// Generate identifier from public key hash
	identifier := generateIdentifierFromPoint(publicKey)

	return &KeyPairIdentity{
		privateKey: privateKey,
		publicKey:  publicKey,
		identifier: identifier,
	}, nil
}

func (k *KeyPairIdentity) GetIdentifier() string {
	return k.identifier
}

func (k *KeyPairIdentity) GetPublicCredential() string {
	return SerializePoint(k.publicKey)
}

func (k *KeyPairIdentity) Sign(message []byte) ([]byte, error) {
	// Create a Schnorr signature
	proof, err := GenerateSchnorrProof(k.privateKey, k.publicKey)
	if err != nil {
		return nil, err
	}

	// Serialize the proof
	data := map[string]string{
		"challenge":  proof.Challenge.String(),
		"response":   proof.Response.String(),
		"commitment": SerializePoint(proof.Commitment),
	}

	return json.Marshal(data)
}

func (k *KeyPairIdentity) Verify(message []byte, signature []byte) bool {
	// Deserialize the proof
	var data map[string]string
	if err := json.Unmarshal(signature, &data); err != nil {
		return false
	}

	challenge, ok := new(big.Int).SetString(data["challenge"], 10)
	if !ok {
		return false
	}

	response, ok := new(big.Int).SetString(data["response"], 10)
	if !ok {
		return false
	}

	commitment, err := DeserializePoint(data["commitment"])
	if err != nil {
		return false
	}

	proof := &SchnorrProof{
		Challenge:  challenge,
		Response:   response,
		Commitment: commitment,
	}

	return VerifySchnorrProof(proof, k.publicKey)
}

func (k *KeyPairIdentity) Serialize() ([]byte, error) {
	data := map[string]string{
		"type":        "keypair",
		"private_key": hex.EncodeToString(k.privateKey.Bytes()),
		"public_key":  SerializePoint(k.publicKey),
		"identifier":  k.identifier,
	}
	return json.Marshal(data)
}

func (k *KeyPairIdentity) GetType() string {
	return "keypair"
}

// GetPublicKey returns the public key (for backward compatibility)
func (k *KeyPairIdentity) GetPublicKey() Point {
	return k.publicKey
}

// KeyPairIdentityProvider implements VoterIdentityProvider for key pairs
type KeyPairIdentityProvider struct{}

func (p *KeyPairIdentityProvider) Generate() (VoterIdentity, error) {
	return NewKeyPairIdentity()
}

func (p *KeyPairIdentityProvider) Load(data []byte) (VoterIdentity, error) {
	var parsed map[string]string
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	if parsed["type"] != "keypair" {
		return nil, fmt.Errorf("invalid identity type: %s", parsed["type"])
	}

	privBytes, err := hex.DecodeString(parsed["private_key"])
	if err != nil {
		return nil, err
	}

	privateKey := new(big.Int).SetBytes(privBytes)
	publicKey, err := DeserializePoint(parsed["public_key"])
	if err != nil {
		return nil, err
	}

	return &KeyPairIdentity{
		privateKey: privateKey,
		publicKey:  publicKey,
		identifier: parsed["identifier"],
	}, nil
}

func (p *KeyPairIdentityProvider) GetProviderType() string {
	return "keypair"
}

// Helper function
func generateIdentifierFromPoint(p Point) string {
	h := sha256.New()
	h.Write(p.X.Bytes())
	h.Write(p.Y.Bytes())
	return hex.EncodeToString(h.Sum(nil))[:16]
}
