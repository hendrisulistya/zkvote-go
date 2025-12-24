package genesis

import (
	"encoding/json"
	"fmt"

	"github.com/JoSoft/zkvote/internal/crypto"
)

// GenerateTrusteeShares generates key shares for all trustees
func GenerateTrusteeShares(genesis *ElectionGenesis, authorityKeys *crypto.AuthorityKeys) ([]*crypto.TrusteeKeyShare, error) {
	threshold := genesis.Crypto.ThresholdScheme.RequiredThreshold
	totalTrustees := genesis.Crypto.ThresholdScheme.TotalTrustees

	// Split the authority private key
	shares, err := crypto.SplitSecret(authorityKeys.PrivateKey, threshold, totalTrustees)
	if err != nil {
		return nil, fmt.Errorf("failed to split secret: %w", err)
	}

	// Create trustee key shares
	trusteeShares := make([]*crypto.TrusteeKeyShare, totalTrustees)
	for i, trustee := range genesis.Crypto.ThresholdScheme.Trustees {
		trusteeShares[i] = &crypto.TrusteeKeyShare{
			TrusteeID: trustee.ID,
			Share:     shares[i],
			PublicKey: trustee.PublicKey,
		}
	}

	return trusteeShares, nil
}

// SaveTrusteeShare saves a trustee's key share to a file
func SaveTrusteeShare(share *crypto.TrusteeKeyShare, filename string) error {
	data, err := json.MarshalIndent(share, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal trustee share: %w", err)
	}

	return saveToFile(filename, data)
}

// LoadTrusteeShare loads a trustee's key share from a file
func LoadTrusteeShare(filename string) (*crypto.TrusteeKeyShare, error) {
	data, err := loadFromFile(filename)
	if err != nil {
		return nil, err
	}

	var share crypto.TrusteeKeyShare
	if err := json.Unmarshal(data, &share); err != nil {
		return nil, fmt.Errorf("failed to unmarshal trustee share: %w", err)
	}

	// Verify share
	if err := crypto.VerifyShare(share.Share); err != nil {
		return nil, fmt.Errorf("invalid share: %w", err)
	}

	return &share, nil
}

// VerifyTrusteeShares verifies that shares can reconstruct the authority key
func VerifyTrusteeShares(shares []*crypto.TrusteeKeyShare, expectedPublicKey crypto.Point) error {
	if len(shares) == 0 {
		return fmt.Errorf("no shares provided")
	}

	threshold := shares[0].Share.Threshold
	if len(shares) < threshold {
		return fmt.Errorf("insufficient shares for verification: need %d, got %d", threshold, len(shares))
	}

	// Extract secret shares
	secretShares := make([]*crypto.SecretShare, len(shares))
	for i, ts := range shares {
		secretShares[i] = ts.Share
	}

	// Reconstruct private key
	reconstructedPrivateKey, err := crypto.ReconstructSecret(secretShares)
	if err != nil {
		return fmt.Errorf("failed to reconstruct secret: %w", err)
	}

	// Verify by computing public key
	curve := crypto.GetCurve()
	x, y := curve.ScalarBaseMult(reconstructedPrivateKey.Bytes())
	reconstructedPublicKey := crypto.Point{X: x, Y: y}

	// Compare with expected public key
	if reconstructedPublicKey.X.Cmp(expectedPublicKey.X) != 0 ||
		reconstructedPublicKey.Y.Cmp(expectedPublicKey.Y) != 0 {
		return fmt.Errorf("reconstructed public key does not match expected")
	}

	return nil
}
