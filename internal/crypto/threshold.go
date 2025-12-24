package crypto

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// SecretShare represents a share in Shamir's Secret Sharing scheme
type SecretShare struct {
	ShareID     int      `json:"share_id"` // 1-based index
	ShareValue  *big.Int `json:"share_value"`
	Threshold   int      `json:"threshold"`    // Minimum shares needed
	TotalShares int      `json:"total_shares"` // Total shares created
}

// TrusteeKeyShare represents a trustee's key share
type TrusteeKeyShare struct {
	TrusteeID string       `json:"trustee_id"`
	Share     *SecretShare `json:"share"`
	PublicKey Point        `json:"public_key"`
}

// SplitSecret splits a secret into n shares with threshold t
// Any t shares can reconstruct the secret
func SplitSecret(secret *big.Int, threshold, totalShares int) ([]*SecretShare, error) {
	if threshold < 2 {
		return nil, fmt.Errorf("threshold must be at least 2")
	}
	if threshold > totalShares {
		return nil, fmt.Errorf("threshold cannot exceed total shares")
	}
	if totalShares < 2 {
		return nil, fmt.Errorf("total shares must be at least 2")
	}

	// Get the curve order (prime field)
	curve := GetCurve()
	prime := curve.Params().N

	// Generate random coefficients for polynomial of degree (threshold - 1)
	// f(x) = a0 + a1*x + a2*x^2 + ... + a(t-1)*x^(t-1)
	// where a0 = secret
	coefficients := make([]*big.Int, threshold)
	coefficients[0] = new(big.Int).Set(secret) // a0 = secret

	for i := 1; i < threshold; i++ {
		coeff, err := rand.Int(rand.Reader, prime)
		if err != nil {
			return nil, fmt.Errorf("failed to generate coefficient: %w", err)
		}
		coefficients[i] = coeff
	}

	// Evaluate polynomial at x = 1, 2, 3, ..., n to get shares
	shares := make([]*SecretShare, totalShares)
	for i := 1; i <= totalShares; i++ {
		x := big.NewInt(int64(i))
		y := evaluatePolynomial(coefficients, x, prime)

		shares[i-1] = &SecretShare{
			ShareID:     i,
			ShareValue:  y,
			Threshold:   threshold,
			TotalShares: totalShares,
		}
	}

	return shares, nil
}

// ReconstructSecret reconstructs the secret from threshold shares
func ReconstructSecret(shares []*SecretShare) (*big.Int, error) {
	if len(shares) == 0 {
		return nil, fmt.Errorf("no shares provided")
	}

	threshold := shares[0].Threshold
	if len(shares) < threshold {
		return nil, fmt.Errorf("insufficient shares: need %d, got %d", threshold, len(shares))
	}

	// Use only threshold shares
	shares = shares[:threshold]

	// Get the curve order
	curve := GetCurve()
	prime := curve.Params().N

	// Lagrange interpolation at x = 0
	secret := big.NewInt(0)

	for i, share := range shares {
		xi := big.NewInt(int64(share.ShareID))
		yi := share.ShareValue

		// Calculate Lagrange basis polynomial at x = 0
		numerator := big.NewInt(1)
		denominator := big.NewInt(1)

		for j, otherShare := range shares {
			if i == j {
				continue
			}

			xj := big.NewInt(int64(otherShare.ShareID))

			// numerator *= (0 - xj) = -xj
			numerator.Mul(numerator, new(big.Int).Neg(xj))
			numerator.Mod(numerator, prime)

			// denominator *= (xi - xj)
			diff := new(big.Int).Sub(xi, xj)
			denominator.Mul(denominator, diff)
			denominator.Mod(denominator, prime)
		}

		// Calculate yi * (numerator / denominator)
		// In modular arithmetic: division = multiplication by modular inverse
		denomInv := new(big.Int).ModInverse(denominator, prime)
		if denomInv == nil {
			return nil, fmt.Errorf("failed to calculate modular inverse")
		}

		term := new(big.Int).Mul(yi, numerator)
		term.Mul(term, denomInv)
		term.Mod(term, prime)

		// Add to secret
		secret.Add(secret, term)
		secret.Mod(secret, prime)
	}

	return secret, nil
}

// evaluatePolynomial evaluates a polynomial at x
func evaluatePolynomial(coefficients []*big.Int, x, prime *big.Int) *big.Int {
	result := big.NewInt(0)
	xPower := big.NewInt(1) // x^0 = 1

	for _, coeff := range coefficients {
		// result += coeff * x^i
		term := new(big.Int).Mul(coeff, xPower)
		result.Add(result, term)
		result.Mod(result, prime)

		// x^(i+1) = x^i * x
		xPower.Mul(xPower, x)
		xPower.Mod(xPower, prime)
	}

	return result
}

// VerifyShare verifies that a share is valid (basic check)
func VerifyShare(share *SecretShare) error {
	if share == nil {
		return fmt.Errorf("share is nil")
	}
	if share.ShareID < 1 || share.ShareID > share.TotalShares {
		return fmt.Errorf("invalid share ID: %d", share.ShareID)
	}
	if share.Threshold < 2 || share.Threshold > share.TotalShares {
		return fmt.Errorf("invalid threshold: %d", share.Threshold)
	}
	if share.ShareValue == nil {
		return fmt.Errorf("share value is nil")
	}
	return nil
}
