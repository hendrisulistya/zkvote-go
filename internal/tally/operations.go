package tally

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/JoSoft/zkvote/internal/aggregation"
	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/genesis"
)

// SavePartialTally saves a partial tally to a file
func SavePartialTally(partial *PartialTally, filename string) error {
	data, err := json.MarshalIndent(partial, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal partial tally: %w", err)
	}

	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadPartialTally loads a partial tally from a file
func LoadPartialTally(filename string) (*PartialTally, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read partial tally: %w", err)
	}

	var partial PartialTally
	if err := json.Unmarshal(data, &partial); err != nil {
		return nil, fmt.Errorf("failed to unmarshal partial tally: %w", err)
	}

	return &partial, nil
}

// SaveFinalTally saves the final tally to a file
func SaveFinalTally(tally *FinalTally, filename string) error {
	data, err := json.MarshalIndent(tally, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal final tally: %w", err)
	}

	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadFinalTally loads the final tally from a file
func LoadFinalTally(filename string) (*FinalTally, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read final tally: %w", err)
	}

	var tally FinalTally
	if err := json.Unmarshal(data, &tally); err != nil {
		return nil, fmt.Errorf("failed to unmarshal final tally: %w", err)
	}

	return &tally, nil
}

// ComputeFinalTally computes the final tally from partial tallies
func ComputeFinalTally(gen *genesis.ElectionGenesis, aggregated *aggregation.AggregatedVotes, partialFiles []string) (*FinalTally, error) {
	// Load all partial tallies
	partials := make([]*PartialTally, 0, len(partialFiles))
	shares := make([]*crypto.SecretShare, 0, len(partialFiles))

	for _, file := range partialFiles {
		partial, err := LoadPartialTally(file)
		if err != nil {
			return nil, fmt.Errorf("failed to load partial tally %s: %w", file, err)
		}

		if err := VerifyPartialTally(partial); err != nil {
			return nil, fmt.Errorf("invalid partial tally %s: %w", file, err)
		}

		partials = append(partials, partial)

		// We need to get the actual share - for now we'll create a placeholder
		// In reality, this would come from the trustee's share file
		share := &crypto.SecretShare{
			ShareID:     partial.ShareID,
			Threshold:   3,
			TotalShares: 5,
		}
		shares = append(shares, share)
	}

	// Verify we have enough partials
	if len(partials) < 3 {
		return nil, fmt.Errorf("insufficient partial tallies: need 3, got %d", len(partials))
	}

	// Combine partial tallies
	numCandidates := len(gen.Candidates)
	tally, err := CombinePartialTallies(partials, aggregated, numCandidates)
	if err != nil {
		return nil, fmt.Errorf("failed to combine partial tallies: %w", err)
	}

	return tally, nil
}
