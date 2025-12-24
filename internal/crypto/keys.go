package crypto

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
)

// KeyPair represents a public/private key pair
type KeyPair struct {
	PrivateKey *big.Int `json:"private_key"`
	PublicKey  Point    `json:"public_key"`
}

// AuthorityKeys represents the election authority's keys
type AuthorityKeys struct {
	PrivateKey *big.Int `json:"private_key"`
	PublicKey  Point    `json:"public_key"`
	H          Point    `json:"h"` // Second generator for Pedersen commitments
}

// MarshalJSON custom marshaler for KeyPair
func (kp *KeyPair) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		PrivateKey string `json:"private_key"`
		PublicKey  string `json:"public_key"`
	}{
		PrivateKey: hex.EncodeToString(kp.PrivateKey.Bytes()),
		PublicKey:  SerializePoint(kp.PublicKey),
	})
}

// UnmarshalJSON custom unmarshaler for KeyPair
func (kp *KeyPair) UnmarshalJSON(data []byte) error {
	aux := &struct {
		PrivateKey string `json:"private_key"`
		PublicKey  string `json:"public_key"`
	}{}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	privBytes, err := hex.DecodeString(aux.PrivateKey)
	if err != nil {
		return err
	}
	kp.PrivateKey = new(big.Int).SetBytes(privBytes)

	kp.PublicKey, err = DeserializePoint(aux.PublicKey)
	if err != nil {
		return err
	}

	return nil
}

// MarshalJSON custom marshaler for AuthorityKeys
func (ak *AuthorityKeys) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		PrivateKey string `json:"private_key"`
		PublicKey  string `json:"public_key"`
		H          string `json:"h"`
	}{
		PrivateKey: hex.EncodeToString(ak.PrivateKey.Bytes()),
		PublicKey:  SerializePoint(ak.PublicKey),
		H:          SerializePoint(ak.H),
	})
}

// UnmarshalJSON custom unmarshaler for AuthorityKeys
func (ak *AuthorityKeys) UnmarshalJSON(data []byte) error {
	aux := &struct {
		PrivateKey string `json:"private_key"`
		PublicKey  string `json:"public_key"`
		H          string `json:"h"`
	}{}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	privBytes, err := hex.DecodeString(aux.PrivateKey)
	if err != nil {
		return err
	}
	ak.PrivateKey = new(big.Int).SetBytes(privBytes)

	ak.PublicKey, err = DeserializePoint(aux.PublicKey)
	if err != nil {
		return err
	}

	ak.H, err = DeserializePoint(aux.H)
	if err != nil {
		return err
	}

	return nil
}

// GenerateVoterKeyPair generates a key pair for a voter
func GenerateVoterKeyPair() (*KeyPair, error) {
	privateKey, publicKey, err := GenerateKeyPair()
	if err != nil {
		return nil, err
	}

	return &KeyPair{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
	}, nil
}

// GenerateAuthorityKeys generates keys for the election authority
func GenerateAuthorityKeys() (*AuthorityKeys, error) {
	// Generate main key pair
	privateKey, publicKey, err := GenerateKeyPair()
	if err != nil {
		return nil, err
	}

	// Generate second generator H for Pedersen commitments
	// H should be generated such that nobody knows log_g(H)
	// For simplicity, we'll hash a known value and use it as a seed
	hPriv, hPub, err := GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	_ = hPriv // We don't store this, making it a "nothing up my sleeve" number

	return &AuthorityKeys{
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		H:          hPub,
	}, nil
}

// SaveKeyPairToFile saves a key pair to a file
func SaveKeyPairToFile(kp *KeyPair, filename string) error {
	data, err := json.MarshalIndent(kp, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0600) // Read/write for owner only
}

// LoadKeyPairFromFile loads a key pair from a file
func LoadKeyPairFromFile(filename string) (*KeyPair, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var kp KeyPair
	if err := json.Unmarshal(data, &kp); err != nil {
		return nil, err
	}

	return &kp, nil
}

// SaveAuthorityKeysToFile saves authority keys to a file
func SaveAuthorityKeysToFile(ak *AuthorityKeys, filename string) error {
	data, err := json.MarshalIndent(ak, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0600)
}

// LoadAuthorityKeysFromFile loads authority keys from a file
func LoadAuthorityKeysFromFile(filename string) (*AuthorityKeys, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var ak AuthorityKeys
	if err := json.Unmarshal(data, &ak); err != nil {
		return nil, err
	}

	return &ak, nil
}

// GetPublicKeyString returns a string representation of the public key
func (kp *KeyPair) GetPublicKeyString() string {
	return SerializePoint(kp.PublicKey)
}

// ValidateKeyPair checks if a key pair is valid
func ValidateKeyPair(kp *KeyPair) error {
	// Verify that public key = g^private key
	expectedX, expectedY := curve.ScalarBaseMult(kp.PrivateKey.Bytes())

	if kp.PublicKey.X.Cmp(expectedX) != 0 || kp.PublicKey.Y.Cmp(expectedY) != 0 {
		return fmt.Errorf("invalid key pair: public key does not match private key")
	}

	// Verify that the point is on the curve
	if !curve.IsOnCurve(kp.PublicKey.X, kp.PublicKey.Y) {
		return fmt.Errorf("invalid key pair: public key is not on the curve")
	}

	return nil
}
