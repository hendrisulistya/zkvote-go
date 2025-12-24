package genesis

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
)

// CreateGenesisConfig contains configuration for creating a genesis block
type CreateGenesisConfig struct {
	ElectionID       string
	Title            string
	Description      string
	Candidates       []Candidate
	Nodes            []Node
	VotingStart      time.Time
	VotingHours      int
	AggregationHours int
	Trustees         []TrusteeInfo
	Threshold        int
}

// CreateGenesis creates a new genesis block
func CreateGenesis(config CreateGenesisConfig) (*ElectionGenesis, *crypto.AuthorityKeys, error) {
	// Validate config
	if err := validateConfig(config); err != nil {
		return nil, nil, err
	}

	// Generate authority keys
	authorityKeys, err := crypto.GenerateAuthorityKeys()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate authority keys: %w", err)
	}

	// Generate second generator H for Pedersen commitments
	h, err := crypto.GenerateSecondGenerator()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate second generator: %w", err)
	}

	// Calculate timeline
	now := time.Now().UTC()
	timeline := Timeline{
		VotingStart:      config.VotingStart,
		VotingHours:      config.VotingHours,
		AggregationHours: config.AggregationHours,
		GenesisTime:      now,
		VotingEnd:        config.VotingStart.Add(time.Duration(config.VotingHours) * time.Hour),
		AggregationEnd:   config.VotingStart.Add(time.Duration(config.VotingHours+config.AggregationHours) * time.Hour),
	}

	// Create genesis block
	genesis := &ElectionGenesis{
		ElectionID:  config.ElectionID,
		Version:     "1.0",
		Title:       config.Title,
		Description: config.Description,
		Candidates:  config.Candidates,
		Nodes:       config.Nodes,
		Timeline:    timeline,
		Crypto: GenesisCrypto{
			Curve:              "P-256",
			AuthorityPublicKey: authorityKeys.PublicKey,
			GeneratorH:         h,
			ThresholdScheme: ThresholdScheme{
				TotalTrustees:     len(config.Trustees),
				RequiredThreshold: config.Threshold,
				Trustees:          config.Trustees,
			},
		},
		CreatedAt:  now,
		Signatures: []TrusteeSignature{},
	}

	// Calculate genesis hash
	hash, err := calculateGenesisHash(genesis)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to calculate genesis hash: %w", err)
	}
	genesis.GenesisHash = hash

	return genesis, authorityKeys, nil
}

// calculateGenesisHash calculates the hash of the genesis block
func calculateGenesisHash(genesis *ElectionGenesis) (string, error) {
	// Create a copy without signatures and hash
	temp := *genesis
	temp.Signatures = nil
	temp.GenesisHash = ""

	// Serialize to JSON
	data, err := json.Marshal(temp)
	if err != nil {
		return "", err
	}

	// Calculate SHA-256 hash
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

// validateConfig validates the genesis configuration
func validateConfig(config CreateGenesisConfig) error {
	if config.ElectionID == "" {
		return fmt.Errorf("election ID is required")
	}
	if config.Title == "" {
		return fmt.Errorf("title is required")
	}
	if len(config.Candidates) < 2 {
		return fmt.Errorf("at least 2 candidates are required")
	}
	if len(config.Nodes) < 1 {
		return fmt.Errorf("at least 1 node is required")
	}
	if config.VotingStart.IsZero() {
		return fmt.Errorf("voting start time is required")
	}
	if config.VotingStart.Before(time.Now()) {
		return fmt.Errorf("voting start must be in the future")
	}
	if config.VotingHours < 1 {
		return fmt.Errorf("voting hours must be at least 1")
	}
	if config.AggregationHours < 1 {
		return fmt.Errorf("aggregation hours must be at least 1")
	}
	if config.Threshold < 2 {
		return fmt.Errorf("threshold must be at least 2")
	}
	if config.Threshold > len(config.Trustees) {
		return fmt.Errorf("threshold cannot exceed total trustees")
	}
	if len(config.Trustees) < 3 {
		return fmt.Errorf("at least 3 trustees are required")
	}

	return nil
}

// SaveGenesis saves the genesis block to a file
func SaveGenesis(genesis *ElectionGenesis, filename string) error {
	data, err := json.MarshalIndent(genesis, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal genesis: %w", err)
	}

	return saveToFile(filename, data)
}

// LoadGenesis loads a genesis block from a file
func LoadGenesis(filename string) (*ElectionGenesis, error) {
	data, err := loadFromFile(filename)
	if err != nil {
		return nil, err
	}

	var genesis ElectionGenesis
	if err := json.Unmarshal(data, &genesis); err != nil {
		return nil, fmt.Errorf("failed to unmarshal genesis: %w", err)
	}

	// Verify hash
	expectedHash, err := calculateGenesisHash(&genesis)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate hash: %w", err)
	}

	if genesis.GenesisHash != expectedHash {
		return nil, fmt.Errorf("genesis hash mismatch: expected %s, got %s", expectedHash, genesis.GenesisHash)
	}

	return &genesis, nil
}

// VerifyGenesis verifies the integrity of a genesis block
func VerifyGenesis(genesis *ElectionGenesis) error {
	// Verify hash
	expectedHash, err := calculateGenesisHash(genesis)
	if err != nil {
		return fmt.Errorf("failed to calculate hash: %w", err)
	}

	if genesis.GenesisHash != expectedHash {
		return fmt.Errorf("genesis hash mismatch")
	}

	// Verify timeline
	if genesis.Timeline.VotingStart.Before(genesis.Timeline.GenesisTime) {
		return fmt.Errorf("voting start is before genesis time")
	}
	if genesis.Timeline.VotingEnd.Before(genesis.Timeline.VotingStart) {
		return fmt.Errorf("voting end is before voting start")
	}
	if genesis.Timeline.AggregationEnd.Before(genesis.Timeline.VotingEnd) {
		return fmt.Errorf("aggregation end is before voting end")
	}

	// Verify threshold
	if genesis.Crypto.ThresholdScheme.RequiredThreshold > genesis.Crypto.ThresholdScheme.TotalTrustees {
		return fmt.Errorf("threshold exceeds total trustees")
	}

	return nil
}
