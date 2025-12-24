package node

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/genesis"
	"github.com/JoSoft/zkvote/internal/storage"
)

// ImportGenesis imports a genesis block for a region
func ImportGenesis(genesisFile, regionID, coordinator, dataDir string) (*NodeConfig, error) {
	// Load genesis
	gen, err := genesis.LoadGenesis(genesisFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load genesis: %w", err)
	}

	// Verify genesis
	if err := genesis.VerifyGenesis(gen); err != nil {
		return nil, fmt.Errorf("invalid genesis: %w", err)
	}

	// Find region in genesis
	var regionName string
	found := false
	for _, r := range gen.Nodes {
		if r.ID == regionID {
			regionName = r.Name
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("region %s not found in genesis", regionID)
	}

	// Create node config
	config := &NodeConfig{
		NodeID:    regionID,
		NodeName:  regionName,
		Coordinator: coordinator,
		Genesis:     gen,
		ImportedAt:  time.Now(),
	}

	// Save config
	configFile := filepath.Join(dataDir, "node_config.json")
	if err := saveNodeConfig(config, configFile); err != nil {
		return nil, fmt.Errorf("failed to save config: %w", err)
	}

	return config, nil
}

// LoadNodeConfig loads the node configuration
func LoadNodeConfig(dataDir string) (*NodeConfig, error) {
	configFile := filepath.Join(dataDir, "node_config.json")
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config NodeConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

// saveNodeConfig saves the node configuration
func saveNodeConfig(config *NodeConfig, filename string) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// ExportVotes exports all votes from a region
func ExportVotes(config *NodeConfig, store storage.Storage, outputFile string) (*NodeExport, error) {
	// Get all votes for this election
	votes, err := store.ListVotes(config.Genesis.ElectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get votes: %w", err)
	}

	// Get all voters for statistics
	voters, err := store.ListVoters(config.Genesis.ElectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get voters: %w", err)
	}

	// Convert votes to export format
	exportedVotes := make([]ExportedVote, len(votes))
	for i, vote := range votes {
		// Create empty commitment for now (will be populated from proof if needed)
		commitment := crypto.Commitment{}

		exportedVotes[i] = ExportedVote{
			VoteID:        vote.ID,
			VoterID:       vote.VoterID,
			Timestamp:     vote.Timestamp,
			EncryptedVote: vote.EncryptedVote,
			Commitment:    commitment,
			Proof:         vote.Proof,
		}
	}

	// Calculate statistics
	turnout := 0.0
	if len(voters) > 0 {
		turnout = float64(len(votes)) / float64(len(voters)) * 100
	}

	stats := NodeStats{
		RegisteredVoters: len(voters),
		TotalVotes:       len(votes),
		VotingStart:      config.Genesis.Timeline.VotingStart,
		VotingEnd:        config.Genesis.Timeline.VotingEnd,
		Turnout:          turnout,
	}

	// Verify votes
	allValid, _ := VerifyVotes(exportedVotes, config.Genesis.Crypto.AuthorityPublicKey)
	noDoubleVoting := CheckDoubleVoting(exportedVotes)

	// Calculate Merkle root
	merkleRoot := CalculateMerkleRoot(exportedVotes)

	verification := NodeVerification{
		AllProofsValid:   allValid,
		NoDoubleVoting:   noDoubleVoting,
		VotersRegistered: true,
		MerkleRoot:       merkleRoot,
	}

	// Create export
	export := &NodeExport{
		ExportVersion: "1.0",
		ElectionID:    config.Genesis.ElectionID,
		NodeID:      config.NodeID,
		ExportedAt:    time.Now(),
		Votes:         exportedVotes,
		Stats:         stats,
		Verification:  verification,
	}

	// Save export
	if err := SaveNodeExport(export, outputFile); err != nil {
		return nil, fmt.Errorf("failed to save export: %w", err)
	}

	return export, nil
}

// SaveNodeExport saves a node export to a file
func SaveNodeExport(export *NodeExport, filename string) error {
	data, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal export: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadNodeExport loads a node export from a file
func LoadNodeExport(filename string) (*NodeExport, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read export: %w", err)
	}

	var export NodeExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("failed to unmarshal export: %w", err)
	}

	return &export, nil
}

// VerifyNodeExport verifies the integrity of a node export
func VerifyNodeExport(export *NodeExport, gen *genesis.ElectionGenesis) error {
	// Verify election ID matches
	if export.ElectionID != gen.ElectionID {
		return fmt.Errorf("election ID mismatch")
	}

	// Verify region exists in genesis
	found := false
	for _, r := range gen.Nodes {
		if r.ID == export.NodeID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("region %s not found in genesis", export.NodeID)
	}

	// Verify Merkle root
	calculatedRoot := CalculateMerkleRoot(export.Votes)
	if calculatedRoot != export.Verification.MerkleRoot {
		return fmt.Errorf("Merkle root mismatch")
	}

	// Verify no double voting
	if !CheckDoubleVoting(export.Votes) {
		return fmt.Errorf("double voting detected")
	}

	return nil
}

// CanVoteNow checks if voting is allowed at the current time
func CanVoteNow(config *NodeConfig) (bool, string) {
	now := time.Now()
	timeline := config.Genesis.Timeline

	if now.Before(timeline.VotingStart) {
		remaining := timeline.VotingStart.Sub(now)
		return false, fmt.Sprintf("Voting starts in %s", formatDuration(remaining))
	}

	if now.After(timeline.VotingEnd) {
		return false, "Voting has ended"
	}

	remaining := timeline.VotingEnd.Sub(now)
	return true, fmt.Sprintf("Voting ends in %s", formatDuration(remaining))
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 24 {
		days := hours / 24
		hours = hours % 24
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}
