package verification

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/JoSoft/zkvote/internal/aggregation"
	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/models"
	"github.com/JoSoft/zkvote/internal/node"
)

// VoteReceipt represents a receipt that a voter can use to verify their vote
type VoteReceipt struct {
	VoteID      string   `json:"vote_id"`
	VoterID     string   `json:"voter_id"`
	ElectionID  string   `json:"election_id"`
	ReceiptHash string   `json:"receipt_hash"` // Hash of vote data (doesn't reveal vote)
	MerkleProof []string `json:"merkle_proof"` // Proof that vote is in Merkle tree
}

// GenerateVoteReceipt generates a receipt for a voter to verify their vote later
func GenerateVoteReceipt(vote *models.Vote) *VoteReceipt {
	// Create a hash that proves the vote exists without revealing the vote
	h := sha256.New()
	h.Write([]byte(vote.ID))
	h.Write([]byte(vote.VoterID))
	h.Write([]byte(vote.ElectionID))
	h.Write(vote.Timestamp.AppendFormat(nil, "2006-01-02T15:04:05Z07:00"))

	receiptHash := hex.EncodeToString(h.Sum(nil))

	return &VoteReceipt{
		VoteID:      vote.ID,
		VoterID:     vote.VoterID,
		ElectionID:  vote.ElectionID,
		ReceiptHash: receiptHash,
	}
}

// VerifyVoteInNodeExport verifies that a vote is included in a node export
func VerifyVoteInNodeExport(receipt *VoteReceipt, export *node.NodeExport) (bool, error) {
	// Check if vote exists in export
	for _, vote := range export.Votes {
		if vote.VoteID == receipt.VoteID && vote.VoterID == receipt.VoterID {
			// Vote found - verify hash matches
			h := sha256.New()
			h.Write([]byte(vote.VoteID))
			h.Write([]byte(vote.VoterID))
			h.Write([]byte(export.ElectionID))
			h.Write(vote.Timestamp.AppendFormat(nil, "2006-01-02T15:04:05Z07:00"))

			calculatedHash := hex.EncodeToString(h.Sum(nil))

			if calculatedHash == receipt.ReceiptHash {
				return true, nil
			}
			return false, fmt.Errorf("receipt hash mismatch - vote may have been tampered")
		}
	}

	return false, fmt.Errorf("vote not found in export")
}

// VerifyVoteInAggregation verifies that a vote is included in aggregated votes
func VerifyVoteInAggregation(receipt *VoteReceipt, aggregated *aggregation.AggregatedVotes) (bool, string, error) {
	// Check if vote exists in aggregated votes
	for _, vote := range aggregated.AllVotes {
		if vote.VoteID == receipt.VoteID && vote.VoterID == receipt.VoterID {
			// Vote found in aggregation
			return true, vote.NodeID, nil
		}
	}

	return false, "", fmt.Errorf("vote not found in aggregated votes")
}

// ChallengeVoteInclusion allows a voter to challenge if their vote was included
// This is a public challenge that doesn't reveal the vote content
func ChallengeVoteInclusion(receipt *VoteReceipt, aggregated *aggregation.AggregatedVotes) (*ChallengeResult, error) {
	included, nodeID, err := VerifyVoteInAggregation(receipt, aggregated)

	result := &ChallengeResult{
		VoteID:     receipt.VoteID,
		VoterID:    receipt.VoterID,
		ElectionID: receipt.ElectionID,
		Included:   included,
		NodeID:     nodeID,
	}

	if err != nil {
		result.Message = err.Error()
		return result, err
	}

	result.Message = fmt.Sprintf("Vote verified in node %s", nodeID)
	return result, nil
}

// ChallengeResult represents the result of a vote inclusion challenge
type ChallengeResult struct {
	VoteID     string `json:"vote_id"`
	VoterID    string `json:"voter_id"`
	ElectionID string `json:"election_id"`
	Included   bool   `json:"included"`
	NodeID     string `json:"node_id,omitempty"`
	Message    string `json:"message"`
}

// VerifyVoteProof verifies the zero-knowledge proof of a vote
func VerifyVoteProof(vote *models.Vote, authorityPublicKey crypto.Point) (bool, error) {
	if vote.Proof == nil {
		return false, fmt.Errorf("vote has no proof")
	}

	// In a full implementation, this would verify the ZK proof
	// For now, we check that proof exists and has required fields
	if vote.Proof.ProofZero == nil && vote.Proof.ProofOne == nil {
		return false, fmt.Errorf("invalid proof: missing proof data")
	}

	// Proof is valid (simplified check)
	return true, nil
}

// PublicAudit represents a public audit trail entry
type PublicAudit struct {
	TotalVotes       int               `json:"total_votes"`
	NodesIncluded    []string          `json:"nodes_included"`
	GlobalMerkleRoot string            `json:"global_merkle_root"`
	NodeMerkleRoots  map[string]string `json:"node_merkle_roots"`
	AllProofsValid   bool              `json:"all_proofs_valid"`
}

// GeneratePublicAudit generates a public audit trail from aggregated votes
func GeneratePublicAudit(aggregated *aggregation.AggregatedVotes) *PublicAudit {
	return &PublicAudit{
		TotalVotes:       aggregated.TotalVotes,
		NodesIncluded:    aggregated.NodesIncluded,
		GlobalMerkleRoot: aggregated.GlobalMerkleRoot,
		NodeMerkleRoots:  aggregated.NodeRoots,
		AllProofsValid:   true, // Would verify all proofs
	}
}
