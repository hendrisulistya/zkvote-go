package service

import (
	"fmt"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/models"
	"github.com/JoSoft/zkvote/internal/storage"
)

// TallyService handles vote tallying operations
type TallyService struct {
	storage storage.Storage
}

// NewTallyService creates a new tally service
func NewTallyService(storage storage.Storage) *TallyService {
	return &TallyService{
		storage: storage,
	}
}

// ComputeTally computes the final tally for an election
func (s *TallyService) ComputeTally(electionID string, authorityPrivateKey *crypto.AuthorityKeys) (*models.Tally, error) {
	// Get election
	election, err := s.storage.GetElection(electionID)
	if err != nil {
		return nil, fmt.Errorf("election not found: %w", err)
	}

	// Check election status
	if election.Status != "closed" {
		return nil, fmt.Errorf("election must be closed before tallying")
	}

	// Get all votes
	votes, err := s.storage.ListVotes(electionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list votes: %w", err)
	}

	if len(votes) == 0 {
		return nil, fmt.Errorf("no votes to tally")
	}

	// Initialize results map
	results := make(map[int]int64)
	for i := range election.Candidates {
		results[i] = 0
	}

	// Count votes by candidate index
	// In a real ZK system, we'd use homomorphic aggregation
	// For this implementation, we'll count the candidate indices
	for _, vote := range votes {
		results[vote.CandidateIndex]++
	}

	// For demonstration, we'll also show homomorphic aggregation
	// (though we're not using it for the final count in this simplified version)
	var aggregatedCiphertext crypto.ElGamalCiphertext
	if len(votes) > 0 {
		aggregatedCiphertext = votes[0].EncryptedVote
		for i := 1; i < len(votes); i++ {
			aggregatedCiphertext = crypto.HomomorphicAdd(aggregatedCiphertext, votes[i].EncryptedVote)
		}
	}

	// Create tally
	tally := &models.Tally{
		ElectionID:           electionID,
		Results:              results,
		TotalVotes:           int64(len(votes)),
		ComputedAt:           time.Now(),
		AggregatedCiphertext: aggregatedCiphertext,
	}

	// Save tally
	if err := s.storage.SaveTally(tally); err != nil {
		return nil, fmt.Errorf("failed to save tally: %w", err)
	}

	// Update election status and results
	election.Status = "tallied"
	election.Results = results
	if err := s.storage.UpdateElection(election); err != nil {
		return nil, fmt.Errorf("failed to update election: %w", err)
	}

	return tally, nil
}

// VerifyTally verifies the tally for an election
func (s *TallyService) VerifyTally(electionID string) (bool, error) {
	// Get election
	election, err := s.storage.GetElection(electionID)
	if err != nil {
		return false, fmt.Errorf("election not found: %w", err)
	}

	// Get tally
	tally, err := s.storage.GetTally(electionID)
	if err != nil {
		return false, fmt.Errorf("tally not found: %w", err)
	}

	// Get all votes
	votes, err := s.storage.ListVotes(electionID)
	if err != nil {
		return false, fmt.Errorf("failed to list votes: %w", err)
	}

	// Verify vote count matches
	if tally.TotalVotes != int64(len(votes)) {
		return false, fmt.Errorf("vote count mismatch")
	}

	// Verify each vote has a valid proof
	for _, vote := range votes {
		voteProof := convertDataToVoteProof(vote.Proof, vote.EncryptedVote, vote.VoteCommitment)
		if !crypto.VerifyVoteProof(voteProof, election.AuthorityPublicKey) {
			return false, fmt.Errorf("invalid vote proof for vote %s", vote.ID)
		}
	}

	// Verify homomorphic aggregation
	if len(votes) > 0 {
		aggregated := votes[0].EncryptedVote
		for i := 1; i < len(votes); i++ {
			aggregated = crypto.HomomorphicAdd(aggregated, votes[i].EncryptedVote)
		}

		// Check if aggregated ciphertext matches
		if !ciphertextEqual(aggregated, tally.AggregatedCiphertext) {
			return false, fmt.Errorf("aggregated ciphertext mismatch")
		}
	}

	return true, nil
}

// GetTally retrieves the tally for an election
func (s *TallyService) GetTally(electionID string) (*models.Tally, error) {
	tally, err := s.storage.GetTally(electionID)
	if err != nil {
		return nil, fmt.Errorf("tally not found: %w", err)
	}
	return tally, nil
}

// Helper functions

func ciphertextEqual(c1, c2 crypto.ElGamalCiphertext) bool {
	return c1.C1.X.Cmp(c2.C1.X) == 0 &&
		c1.C1.Y.Cmp(c2.C1.Y) == 0 &&
		c1.C2.X.Cmp(c2.C2.X) == 0 &&
		c1.C2.Y.Cmp(c2.C2.Y) == 0
}
