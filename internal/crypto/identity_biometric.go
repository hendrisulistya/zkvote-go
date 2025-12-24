package crypto

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// BiometricIdentity implements VoterIdentity using biometric data
// This is a template for custom biometric implementations
type BiometricIdentity struct {
	biometricType string // "fingerprint", "facial", "iris", etc.
	biometricHash string // Hash of the biometric template
	identifier    string
	publicData    map[string]interface{} // Additional public data
}

// NewBiometricIdentity creates a new biometric identity
// biometricData should be the raw biometric template (e.g., fingerprint minutiae)
func NewBiometricIdentity(biometricType string, biometricData []byte, publicData map[string]interface{}) (*BiometricIdentity, error) {
	// Hash the biometric data for privacy
	h := sha256.New()
	h.Write(biometricData)
	biometricHash := hex.EncodeToString(h.Sum(nil))

	// Generate identifier
	identifier := biometricHash[:16]

	return &BiometricIdentity{
		biometricType: biometricType,
		biometricHash: biometricHash,
		identifier:    identifier,
		publicData:    publicData,
	}, nil
}

func (b *BiometricIdentity) GetIdentifier() string {
	return b.identifier
}

func (b *BiometricIdentity) GetPublicCredential() string {
	// Return the hash, not the actual biometric data
	return b.biometricHash
}

func (b *BiometricIdentity) Sign(message []byte) ([]byte, error) {
	// For biometric identity, the "signature" is a proof that the user
	// has access to the biometric data
	// In a real implementation, this would involve:
	// 1. Capturing fresh biometric data
	// 2. Matching it against the stored template
	// 3. Creating a cryptographic proof of the match

	// For this template, we'll create a simple hash-based proof
	h := sha256.New()
	h.Write([]byte(b.biometricHash))
	h.Write(message)
	signature := h.Sum(nil)

	proof := map[string]interface{}{
		"type":      b.biometricType,
		"signature": hex.EncodeToString(signature),
		"timestamp": fmt.Sprintf("%d", len(message)), // Placeholder
	}

	return json.Marshal(proof)
}

func (b *BiometricIdentity) Verify(message []byte, signature []byte) bool {
	// Verify the biometric proof
	var proof map[string]interface{}
	if err := json.Unmarshal(signature, &proof); err != nil {
		return false
	}

	// Reconstruct expected signature
	h := sha256.New()
	h.Write([]byte(b.biometricHash))
	h.Write(message)
	expectedSig := hex.EncodeToString(h.Sum(nil))

	actualSig, ok := proof["signature"].(string)
	if !ok {
		return false
	}

	return expectedSig == actualSig
}

func (b *BiometricIdentity) Serialize() ([]byte, error) {
	data := map[string]interface{}{
		"type":           "biometric",
		"biometric_type": b.biometricType,
		"biometric_hash": b.biometricHash,
		"identifier":     b.identifier,
		"public_data":    b.publicData,
	}
	return json.Marshal(data)
}

func (b *BiometricIdentity) GetType() string {
	return fmt.Sprintf("biometric:%s", b.biometricType)
}

// BiometricIdentityProvider implements VoterIdentityProvider for biometrics
type BiometricIdentityProvider struct {
	biometricType string
}

func NewBiometricIdentityProvider(biometricType string) *BiometricIdentityProvider {
	return &BiometricIdentityProvider{
		biometricType: biometricType,
	}
}

func (p *BiometricIdentityProvider) Generate() (VoterIdentity, error) {
	return nil, fmt.Errorf("biometric identity must be created with actual biometric data, use NewBiometricIdentity")
}

func (p *BiometricIdentityProvider) Load(data []byte) (VoterIdentity, error) {
	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}

	identityType, ok := parsed["type"].(string)
	if !ok || identityType != "biometric" {
		return nil, fmt.Errorf("invalid identity type")
	}

	biometricType, _ := parsed["biometric_type"].(string)
	biometricHash, _ := parsed["biometric_hash"].(string)
	identifier, _ := parsed["identifier"].(string)
	publicData, _ := parsed["public_data"].(map[string]interface{})

	return &BiometricIdentity{
		biometricType: biometricType,
		biometricHash: biometricHash,
		identifier:    identifier,
		publicData:    publicData,
	}, nil
}

func (p *BiometricIdentityProvider) GetProviderType() string {
	return fmt.Sprintf("biometric:%s", p.biometricType)
}

// Example: FingerprintIdentity is a convenience wrapper
func NewFingerprintIdentity(fingerprintData []byte, metadata map[string]interface{}) (*BiometricIdentity, error) {
	return NewBiometricIdentity("fingerprint", fingerprintData, metadata)
}

// Example: Create identity from multiple fingerprints
func NewMultiFingerprintIdentity(fingerprintDataList [][]byte, metadata map[string]interface{}) (*BiometricIdentity, error) {
	// Combine multiple fingerprints
	h := sha256.New()
	for _, fp := range fingerprintDataList {
		h.Write(fp)
	}
	combinedData := h.Sum(nil)

	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	metadata["fingerprint_count"] = len(fingerprintDataList)

	return NewBiometricIdentity("fingerprint_multi", combinedData, metadata)
}
