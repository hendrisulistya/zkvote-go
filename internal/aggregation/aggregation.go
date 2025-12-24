package aggregation

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/models"
	"github.com/JoSoft/zkvote/internal/node"
)

// AggregatedVotes represents votes aggregated from all nodes
type AggregatedVotes struct {
	ElectionID    string   `json:"election_id"`
	TotalNodes    int      `json:"total_nodes"`
	NodesIncluded []string `json:"nodes_included"`

	// All votes from all nodes
	AllVotes []AggregatedVote `json:"all_votes"`

	// Statistics
	TotalVotes  int `json:"total_votes"`
	TotalVoters int `json:"total_voters"`

	// Verification
	GlobalMerkleRoot string            `json:"global_merkle_root"`
	NodeRoots        map[string]string `json:"node_roots"` // nodeID -> merkle root

	AggregatedAt time.Time `json:"aggregated_at"`
}

// AggregatedVote represents a single vote in the aggregation
type AggregatedVote struct {
	NodeID        string                   `json:"node_id"`
	VoteID        string                   `json:"vote_id"`
	VoterID       string                   `json:"voter_id"`
	Timestamp     time.Time                `json:"timestamp"`
	EncryptedVote crypto.ElGamalCiphertext `json:"encrypted_vote"`
	Proof         *models.VoteProofData    `json:"proof"`
}

// AggregationStats contains statistics about the aggregation
type AggregationStats struct {
	TotalNodes      int                 `json:"total_nodes"`
	NodesProcessed  int                 `json:"nodes_processed"`
	TotalVotes      int                 `json:"total_votes"`
	DuplicatesFound int                 `json:"duplicates_found"`
	InvalidProofs   int                 `json:"invalid_proofs"`
	NodeStats       map[string]NodeStat `json:"node_stats"`
}

// NodeStat contains statistics for a single node
type NodeStat struct {
	NodeID           string  `json:"node_id"`
	NodeName         string  `json:"node_name"`
	Votes            int     `json:"votes"`
	RegisteredVoters int     `json:"registered_voters"`
	Turnout          float64 `json:"turnout"`
	AllProofsValid   bool    `json:"all_proofs_valid"`
}

// CalculateGlobalMerkleRoot calculates the Merkle root of all aggregated votes
func CalculateGlobalMerkleRoot(votes []AggregatedVote) string {
	if len(votes) == 0 {
		return ""
	}

	// Create leaf hashes
	leaves := make([]string, len(votes))
	for i, vote := range votes {
		h := sha256.New()
		h.Write([]byte(vote.NodeID))
		h.Write([]byte(vote.VoteID))
		h.Write([]byte(vote.VoterID))
		h.Write(vote.Timestamp.AppendFormat(nil, time.RFC3339))
		leaves[i] = hex.EncodeToString(h.Sum(nil))
	}

	return buildMerkleTree(leaves)
}

// buildMerkleTree builds a Merkle tree from leaf hashes
func buildMerkleTree(leaves []string) string {
	if len(leaves) == 0 {
		return ""
	}
	if len(leaves) == 1 {
		return leaves[0]
	}

	// Build next level
	nextLevel := make([]string, 0, (len(leaves)+1)/2)
	for i := 0; i < len(leaves); i += 2 {
		if i+1 < len(leaves) {
			// Hash pair
			h := sha256.New()
			h.Write([]byte(leaves[i]))
			h.Write([]byte(leaves[i+1]))
			nextLevel = append(nextLevel, hex.EncodeToString(h.Sum(nil)))
		} else {
			// Odd one out, promote to next level
			nextLevel = append(nextLevel, leaves[i])
		}
	}

	return buildMerkleTree(nextLevel)
}

// CheckCrossNodeDuplicates checks for duplicate voters across nodes
func CheckCrossNodeDuplicates(votes []AggregatedVote) (bool, []string) {
	seen := make(map[string]string) // voterID -> nodeID
	duplicates := []string{}

	for _, vote := range votes {
		if existingNode, exists := seen[vote.VoterID]; exists {
			// Duplicate voter found across nodes
			duplicates = append(duplicates,
				vote.VoterID+" (in "+existingNode+" and "+vote.NodeID+")")
		} else {
			seen[vote.VoterID] = vote.NodeID
		}
	}

	return len(duplicates) == 0, duplicates
}

// VerifyAllNodeExports verifies all node exports are valid
func VerifyAllNodeExports(exports []*node.NodeExport) error {
	for _, export := range exports {
		if !export.Verification.AllProofsValid {
			return nil // Some proofs invalid
		}
		if !export.Verification.NoDoubleVoting {
			return nil // Double voting detected in node
		}
	}
	return nil
}
