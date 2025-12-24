# ZK Vote - Identity Provider Extension Guide

This guide explains how to implement custom voter identity providers for the ZK Vote system, enabling authentication methods like fingerprint scanning, facial recognition, or any other custom authentication mechanism.

## Overview

The ZK Vote system uses an identity-agnostic architecture that allows you to plug in custom authentication methods. Instead of being limited to cryptographic key pairs, you can implement:

- **Biometric authentication** (fingerprint, facial recognition, iris scanning)
- **Multi-factor authentication**
- **Hardware security tokens**
- **Custom authentication protocols**

## Identity Provider Interface

All identity providers must implement the `VoterIdentity` interface:

```go
type VoterIdentity interface {
    GetIdentifier() string
    GetPublicCredential() string
    Sign(message []byte) ([]byte, error)
    Verify(message []byte, signature []byte) bool
    Serialize() ([]byte, error)
    GetType() string
}
```

## Example: Fingerprint Authentication

### 1. Create Your Identity Implementation

```go
package myauth

import (
    "github.com/JoSoft/zkvote/internal/crypto"
)

type FingerprintIdentity struct {
    fingerprintHash string
    identifier      string
    // Your custom fields
}

func (f *FingerprintIdentity) GetIdentifier() string {
    return f.identifier
}

func (f *FingerprintIdentity) GetPublicCredential() string {
    return f.fingerprintHash
}

func (f *FingerprintIdentity) Sign(message []byte) ([]byte, error) {
    // Implement your signing logic
    // This should prove the user has access to their fingerprint
    // without revealing the actual fingerprint data
}

func (f *FingerprintIdentity) Verify(message []byte, signature []byte) bool {
    // Implement verification logic
}

func (f *FingerprintIdentity) Serialize() ([]byte, error) {
    // Serialize to JSON or other format
}

func (f *FingerprintIdentity) GetType() string {
    return "fingerprint"
}
```

### 2. Create a Provider

```go
type FingerprintProvider struct {
    scanner FingerprintScanner // Your hardware interface
}

func (p *FingerprintProvider) Generate() (crypto.VoterIdentity, error) {
    // Capture fingerprint from scanner
    fingerprintData := p.scanner.Capture()
    
    // Create identity
    return NewFingerprintIdentity(fingerprintData)
}

func (p *FingerprintProvider) Load(data []byte) (crypto.VoterIdentity, error) {
    // Load from serialized data
}

func (p *FingerprintProvider) GetProviderType() string {
    return "fingerprint"
}
```

### 3. Register Your Provider

```go
import "github.com/JoSoft/zkvote/internal/crypto"

func main() {
    im := crypto.NewIdentityManager()
    im.RegisterProvider(&FingerprintProvider{
        scanner: myFingerprintScanner,
    })
    
    // Now you can use it
    identity, _ := im.CreateIdentity("fingerprint")
}
```

## Built-in Implementations

### KeyPair Identity (Default)

Uses elliptic curve cryptography:

```bash
# Generate keypair identity
zkvote voter keygen --type keypair --output voter.key

# Register
zkvote voter register <election-id> --key voter.key
```

### Biometric Identity (Template)

Template for biometric authentication:

```go
// Create from 10 fingerprints
fingerprintData := [][]byte{
    fingerprint1, fingerprint2, ..., fingerprint10,
}

identity, err := crypto.NewMultiFingerprintIdentity(
    fingerprintData,
    map[string]interface{}{
        "device_id": "scanner_001",
        "quality_score": 95,
    },
)
```

## API Integration

### Registration with Custom Identity

```bash
curl -X POST http://localhost:8080/api/elections/<id>/register \
  -H "Content-Type: application/json" \
  -d '{
    "identity_type": "biometric:fingerprint",
    "public_credential": "<fingerprint-hash>",
    "identity_metadata": {
      "fingerprint_count": 10,
      "device_id": "scanner_001"
    }
  }'
```

### Voting with Custom Identity

```bash
curl -X POST http://localhost:8080/api/elections/<id>/vote \
  -H "Content-Type: application/json" \
  -d '{
    "voter_id": "<voter-id>",
    "candidate_index": 0,
    "identity_signature": "<base64-encoded-signature>"
  }'
```

## Security Considerations

### For Biometric Implementations

1. **Never store raw biometric data** - Always use hashes or templates
2. **Use secure matching** - Implement fuzzy matching with threshold
3. **Prevent replay attacks** - Include timestamps or nonces in signatures
4. **Protect templates** - Encrypt biometric templates at rest

### For All Implementations

1. **Unique identifiers** - Ensure GetIdentifier() returns unique values
2. **Non-reversible credentials** - Public credentials should not reveal private data
3. **Secure serialization** - Encrypt sensitive data when saving to disk
4. **Audit trail** - Log authentication attempts

## Example: Multi-Fingerprint System

```go
package main

import (
    "github.com/JoSoft/zkvote/internal/crypto"
)

func registerVoterWithFingerprints() {
    // Capture 10 fingerprints
    var fingerprints [][]byte
    for i := 0; i < 10; i++ {
        fp := captureFingerprintFromScanner()
        fingerprints = append(fingerprints, fp)
    }
    
    // Create identity
    identity, err := crypto.NewMultiFingerprintIdentity(
        fingerprints,
        map[string]interface{}{
            "capture_date": time.Now(),
            "device_model": "SecureScan 3000",
        },
    )
    if err != nil {
        panic(err)
    }
    
    // Save identity
    im := crypto.NewIdentityManager()
    err = im.SaveIdentity(identity, "voter_fingerprints.id")
    if err != nil {
        panic(err)
    }
    
    // Register with election
    // Use identity.GetPublicCredential() for registration
}

func voteWithFingerprints() {
    // Load identity
    im := crypto.NewIdentityManager()
    identity, err := im.LoadIdentity("voter_fingerprints.id")
    if err != nil {
        panic(err)
    }
    
    // Create vote message
    voteMessage := []byte("vote-for-candidate-0")
    
    // Sign with fingerprint (requires fresh scan)
    signature, err := identity.Sign(voteMessage)
    if err != nil {
        panic(err)
    }
    
    // Submit vote with signature
    // ...
}
```

## Testing Your Implementation

```go
func TestCustomIdentity(t *testing.T) {
    // Create identity
    identity, err := NewMyCustomIdentity()
    assert.NoError(t, err)
    
    // Test signing
    message := []byte("test message")
    signature, err := identity.Sign(message)
    assert.NoError(t, err)
    
    // Test verification
    valid := identity.Verify(message, signature)
    assert.True(t, valid)
    
    // Test serialization
    data, err := identity.Serialize()
    assert.NoError(t, err)
    
    // Test deserialization
    provider := &MyCustomProvider{}
    loaded, err := provider.Load(data)
    assert.NoError(t, err)
    assert.Equal(t, identity.GetIdentifier(), loaded.GetIdentifier())
}
```

## Best Practices

1. **Implement proper error handling** - Return meaningful errors
2. **Use constant-time comparisons** - Prevent timing attacks
3. **Document your implementation** - Explain security assumptions
4. **Provide migration paths** - Allow users to upgrade authentication methods
5. **Test thoroughly** - Include unit tests and integration tests

## Support

For questions or issues with custom identity providers, please open an issue on GitHub or consult the main documentation.
