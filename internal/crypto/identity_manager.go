package crypto

import (
	"encoding/json"
	"fmt"
	"os"
)

// IdentityManager manages voter identities
type IdentityManager struct {
	providers map[string]VoterIdentityProvider
}

// NewIdentityManager creates a new identity manager
func NewIdentityManager() *IdentityManager {
	im := &IdentityManager{
		providers: make(map[string]VoterIdentityProvider),
	}

	// Register default providers
	im.RegisterProvider(&KeyPairIdentityProvider{})
	im.RegisterProvider(NewBiometricIdentityProvider("fingerprint"))
	im.RegisterProvider(NewBiometricIdentityProvider("facial"))
	im.RegisterProvider(NewBiometricIdentityProvider("iris"))

	return im
}

// RegisterProvider registers a new identity provider
func (im *IdentityManager) RegisterProvider(provider VoterIdentityProvider) {
	im.providers[provider.GetProviderType()] = provider
}

// GetProvider returns a provider by type
func (im *IdentityManager) GetProvider(providerType string) (VoterIdentityProvider, error) {
	provider, ok := im.providers[providerType]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerType)
	}
	return provider, nil
}

// SaveIdentity saves a voter identity to a file
func (im *IdentityManager) SaveIdentity(identity VoterIdentity, filename string) error {
	data, err := identity.Serialize()
	if err != nil {
		return fmt.Errorf("failed to serialize identity: %w", err)
	}

	// Wrap with metadata
	wrapper := map[string]interface{}{
		"type": identity.GetType(),
		"data": json.RawMessage(data),
	}

	wrappedData, err := json.MarshalIndent(wrapper, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal wrapper: %w", err)
	}

	return os.WriteFile(filename, wrappedData, 0600)
}

// LoadIdentity loads a voter identity from a file
func (im *IdentityManager) LoadIdentity(filename string) (VoterIdentity, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Unwrap metadata
	var wrapper map[string]interface{}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, fmt.Errorf("failed to unmarshal wrapper: %w", err)
	}

	identityType, ok := wrapper["type"].(string)
	if !ok {
		return nil, fmt.Errorf("missing or invalid type field")
	}

	identityData, ok := wrapper["data"].(json.RawMessage)
	if !ok {
		return nil, fmt.Errorf("missing or invalid data field")
	}

	// Determine provider type from identity type
	providerType := identityType
	if len(identityType) > 10 && identityType[:10] == "biometric:" {
		// Extract base type for biometric
		providerType = identityType
	}

	provider, err := im.GetProvider(providerType)
	if err != nil {
		// Try base provider for biometric types
		if len(identityType) > 10 && identityType[:10] == "biometric:" {
			provider, err = im.GetProvider("biometric:fingerprint")
			if err != nil {
				return nil, fmt.Errorf("failed to get provider: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to get provider: %w", err)
		}
	}

	return provider.Load(identityData)
}

// CreateIdentity creates a new identity using the specified provider
func (im *IdentityManager) CreateIdentity(providerType string) (VoterIdentity, error) {
	provider, err := im.GetProvider(providerType)
	if err != nil {
		return nil, err
	}

	return provider.Generate()
}

// ListProviders returns all registered provider types
func (im *IdentityManager) ListProviders() []string {
	types := make([]string, 0, len(im.providers))
	for t := range im.providers {
		types = append(types, t)
	}
	return types
}
