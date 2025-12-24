package aggregation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/JoSoft/zkvote/internal/genesis"
	"github.com/JoSoft/zkvote/internal/node"
)

// CombineNodeExports combines multiple node exports into aggregated votes
func CombineNodeExports(gen *genesis.ElectionGenesis, exportFiles []string) (*AggregatedVotes, *AggregationStats, error) {
	// Load all exports
	exports := make([]*node.NodeExport, 0, len(exportFiles))
	for _, file := range exportFiles {
		export, err := node.LoadNodeExport(file)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to load export %s: %w", file, err)
		}
		exports = append(exports, export)
	}

	// Verify all exports
	stats := &AggregationStats{
		TotalNodes:     len(gen.Nodes),
		NodesProcessed: len(exports),
		NodeStats:      make(map[string]NodeStat),
	}

	// Verify each export against genesis
	for _, export := range exports {
		if err := node.VerifyNodeExport(export, gen); err != nil {
			return nil, nil, fmt.Errorf("export verification failed for node %s: %w", export.NodeID, err)
		}

		// Collect node stats
		stats.NodeStats[export.NodeID] = NodeStat{
			NodeID:           export.NodeID,
			NodeName:         getNodeName(gen, export.NodeID),
			Votes:            export.Stats.TotalVotes,
			RegisteredVoters: export.Stats.RegisteredVoters,
			Turnout:          export.Stats.Turnout,
			AllProofsValid:   export.Verification.AllProofsValid,
		}

		if !export.Verification.AllProofsValid {
			stats.InvalidProofs++
		}
	}

	// Combine all votes
	allVotes := make([]AggregatedVote, 0)
	nodeRoots := make(map[string]string)
	nodesIncluded := make([]string, 0, len(exports))

	for _, export := range exports {
		nodesIncluded = append(nodesIncluded, export.NodeID)
		nodeRoots[export.NodeID] = export.Verification.MerkleRoot

		for _, vote := range export.Votes {
			allVotes = append(allVotes, AggregatedVote{
				NodeID:        export.NodeID,
				VoteID:        vote.VoteID,
				VoterID:       vote.VoterID,
				Timestamp:     vote.Timestamp,
				EncryptedVote: vote.EncryptedVote,
				Proof:         vote.Proof,
			})
		}
	}

	stats.TotalVotes = len(allVotes)

	// Check for cross-node duplicates
	noDuplicates, duplicates := CheckCrossNodeDuplicates(allVotes)
	if !noDuplicates {
		stats.DuplicatesFound = len(duplicates)
		return nil, stats, fmt.Errorf("cross-node duplicate voters found: %v", duplicates)
	}

	// Calculate global Merkle root
	globalRoot := CalculateGlobalMerkleRoot(allVotes)

	// Create aggregated votes
	aggregated := &AggregatedVotes{
		ElectionID:       gen.ElectionID,
		TotalNodes:       len(gen.Nodes),
		NodesIncluded:    nodesIncluded,
		AllVotes:         allVotes,
		TotalVotes:       len(allVotes),
		GlobalMerkleRoot: globalRoot,
		NodeRoots:        nodeRoots,
		AggregatedAt:     time.Now(),
	}

	return aggregated, stats, nil
}

// SaveAggregatedVotes saves aggregated votes to a file
func SaveAggregatedVotes(aggregated *AggregatedVotes, filename string) error {
	data, err := json.MarshalIndent(aggregated, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal aggregated votes: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

// LoadAggregatedVotes loads aggregated votes from a file
func LoadAggregatedVotes(filename string) (*AggregatedVotes, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read aggregated votes: %w", err)
	}

	var aggregated AggregatedVotes
	if err := json.Unmarshal(data, &aggregated); err != nil {
		return nil, fmt.Errorf("failed to unmarshal aggregated votes: %w", err)
	}

	return &aggregated, nil
}

// VerifyAggregatedVotes verifies the integrity of aggregated votes
func VerifyAggregatedVotes(aggregated *AggregatedVotes) error {
	// Verify global Merkle root
	calculatedRoot := CalculateGlobalMerkleRoot(aggregated.AllVotes)
	if calculatedRoot != aggregated.GlobalMerkleRoot {
		return fmt.Errorf("global Merkle root mismatch")
	}

	// Verify no cross-node duplicates
	noDuplicates, duplicates := CheckCrossNodeDuplicates(aggregated.AllVotes)
	if !noDuplicates {
		return fmt.Errorf("cross-node duplicate voters found: %v", duplicates)
	}

	return nil
}

// getNodeName gets the node name from genesis
func getNodeName(gen *genesis.ElectionGenesis, nodeID string) string {
	for _, node := range gen.Nodes {
		if node.ID == nodeID {
			return node.Name
		}
	}
	return nodeID
}

// VerifyNodeExports verifies all node exports before aggregation
func VerifyNodeExports(gen *genesis.ElectionGenesis, exportFiles []string) error {
	for _, file := range exportFiles {
		export, err := node.LoadNodeExport(file)
		if err != nil {
			return fmt.Errorf("failed to load export %s: %w", file, err)
		}

		if err := node.VerifyNodeExport(export, gen); err != nil {
			return fmt.Errorf("verification failed for %s: %w", file, err)
		}
	}
	return nil
}
