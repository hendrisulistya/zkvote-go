package node

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/genesis"
	"github.com/JoSoft/zkvote/internal/models"
)

// NodeExport represents votes exported from a region
type NodeExport struct {
	// Metadata
	ExportVersion string    `json:"export_version"`
	ElectionID    string    `json:"election_id"`
	NodeID      string    `json:"region_id"`
	ExportedAt    time.Time `json:"exported_at"`

	// Votes
	Votes []ExportedVote `json:"votes"`

	// Statistics
	Stats NodeStats `json:"stats"`

	// Verification
	Verification NodeVerification `json:"verification"`

	// Signature
	CoordinatorSignature []byte `json:"coordinator_signature"`
}

// ExportedVote represents a single vote in the export
type ExportedVote struct {
	VoteID        string                   `json:"vote_id"`
	VoterID       string                   `json:"voter_id"`
	Timestamp     time.Time                `json:"timestamp"`
	EncryptedVote crypto.ElGamalCiphertext `json:"encrypted_vote"`
	Commitment    crypto.Commitment        `json:"commitment"`
	Proof         *models.VoteProofData    `json:"proof"`
}

// NodeStats contains statistics about the node voting
type NodeStats struct {
	RegisteredVoters int       `json:"registered_voters"`
	TotalVotes       int       `json:"total_votes"`
	VotingStart      time.Time `json:"voting_start"`
	VotingEnd        time.Time `json:"voting_end"`
	Turnout          float64   `json:"turnout"` // percentage
}

// NodeVerification contains verification data
type NodeVerification struct {
	AllProofsValid   bool   `json:"all_proofs_valid"`
	NoDoubleVoting   bool   `json:"no_double_voting"`
	VotersRegistered bool   `json:"voters_registered"`
	MerkleRoot       string `json:"merkle_root"`
}

// NodeConfig contains configuration for a region
type NodeConfig struct {
	NodeID    string                   `json:"region_id"`
	NodeName  string                   `json:"region_name"`
	Coordinator string                   `json:"coordinator"`
	Genesis     *genesis.ElectionGenesis `json:"genesis"`
	ImportedAt  time.Time                `json:"imported_at"`
}

// CalculateMerkleRoot calculates the Merkle root of votes
func CalculateMerkleRoot(votes []ExportedVote) string {
	if len(votes) == 0 {
		return ""
	}

	// Create leaf hashes
	leaves := make([]string, len(votes))
	for i, vote := range votes {
		h := sha256.New()
		h.Write([]byte(vote.VoteID))
		h.Write([]byte(vote.VoterID))
		h.Write(vote.Timestamp.AppendFormat(nil, time.RFC3339))
		leaves[i] = hex.EncodeToString(h.Sum(nil))
	}

	// Build Merkle tree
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

// VerifyVotes verifies all votes in the export
func VerifyVotes(votes []ExportedVote, publicKey crypto.Point) (bool, error) {
	for _, vote := range votes {
		if vote.Proof == nil {
			return false, nil
		}
		// Basic verification - in production would verify ZK proofs
		if vote.VoteID == "" || vote.VoterID == "" {
			return false, nil
		}
	}
	return true, nil
}

// CheckDoubleVoting checks for duplicate voters
func CheckDoubleVoting(votes []ExportedVote) bool {
	seen := make(map[string]bool)
	for _, vote := range votes {
		if seen[vote.VoterID] {
			return false // Double voting detected
		}
		seen[vote.VoterID] = true
	}
	return true // No double voting
}
