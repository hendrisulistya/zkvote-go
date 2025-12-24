package crypto

// VoterIdentity represents an abstract voter identity
// This can be implemented by various authentication methods
type VoterIdentity interface {
	// GetIdentifier returns a unique identifier for this voter
	GetIdentifier() string

	// GetPublicCredential returns the public credential used for registration
	// This could be a public key, fingerprint hash, or any other public identifier
	GetPublicCredential() string

	// Sign creates a signature/proof of identity for voting
	// The implementation depends on the identity type
	Sign(message []byte) ([]byte, error)

	// Verify verifies a signature/proof
	Verify(message []byte, signature []byte) bool

	// Serialize converts the identity to a storable format
	Serialize() ([]byte, error)

	// GetType returns the type of identity (e.g., "keypair", "fingerprint", "facial")
	GetType() string
}

// VoterIdentityProvider is a factory for creating voter identities
type VoterIdentityProvider interface {
	// Generate creates a new voter identity
	Generate() (VoterIdentity, error)

	// Load loads an identity from serialized data
	Load(data []byte) (VoterIdentity, error)

	// GetProviderType returns the provider type
	GetProviderType() string
}
