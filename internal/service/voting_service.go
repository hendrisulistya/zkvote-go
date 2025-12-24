package service

import (
	"fmt"
	"math/big"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/models"
	"github.com/JoSoft/zkvote/internal/storage"
)

// VotingService handles voting operations
type VotingService struct {
	storage storage.Storage
}

// NewVotingService creates a new voting service
func NewVotingService(storage storage.Storage) *VotingService {
	return &VotingService{
		storage: storage,
	}
}

// CastVote casts a vote in an election
func (s *VotingService) CastVote(electionID, voterID string, candidateIndex int) (*models.Vote, error) {
	// Get election
	election, err := s.storage.GetElection(electionID)
	if err != nil {
		return nil, fmt.Errorf("election not found: %w", err)
	}

	// Check election status
	if election.Status != "active" {
		return nil, fmt.Errorf("election is not active")
	}

	// Validate candidate index
	if candidateIndex < 0 || candidateIndex >= len(election.Candidates) {
		return nil, fmt.Errorf("invalid candidate index")
	}

	// Get voter
	voter, err := s.storage.GetVoter(electionID, voterID)
	if err != nil {
		return nil, fmt.Errorf("voter not found: %w", err)
	}

	// Check if voter has already voted
	if voter.HasVoted {
		return nil, fmt.Errorf("voter has already voted")
	}

	// Encrypt the vote (1 for chosen candidate, 0 for others)
	// For simplicity, we'll encrypt just a 1 to indicate a vote
	vote := big.NewInt(1)
	encryptedVote, randomness, err := crypto.ElGamalEncrypt(vote, election.AuthorityPublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt vote: %w", err)
	}

	// Generate zero-knowledge proof that the vote is valid (0 or 1)
	voteProof, err := crypto.GenerateVoteProof(1, randomness, encryptedVote, election.AuthorityPublicKey, election.H)
	if err != nil {
		return nil, fmt.Errorf("failed to generate vote proof: %w", err)
	}

	// Convert proof to serializable format
	proofData := convertVoteProofToData(voteProof)

	// Create vote record
	voteID, err := generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate vote ID: %w", err)
	}

	voteRecord := &models.Vote{
		ID:             voteID,
		ElectionID:     electionID,
		VoterID:        voterID,
		Timestamp:      time.Now(),
		EncryptedVote:  encryptedVote,
		VoteCommitment: voteProof.VoteCommitment,
		Proof:          proofData,
		CandidateIndex: candidateIndex, // Stored but not revealed until tally
	}

	// Save vote
	if err := s.storage.SaveVote(voteRecord); err != nil {
		return nil, fmt.Errorf("failed to save vote: %w", err)
	}

	// Mark voter as having voted
	voter.HasVoted = true
	if err := s.storage.UpdateVoter(voter); err != nil {
		return nil, fmt.Errorf("failed to update voter: %w", err)
	}

	return voteRecord, nil
}

// VerifyVote verifies a vote's zero-knowledge proof
func (s *VotingService) VerifyVote(voteID string) (bool, error) {
	// Get vote
	vote, err := s.storage.GetVote(voteID)
	if err != nil {
		return false, fmt.Errorf("vote not found: %w", err)
	}

	// Get election
	election, err := s.storage.GetElection(vote.ElectionID)
	if err != nil {
		return false, fmt.Errorf("election not found: %w", err)
	}

	// Convert proof data back to VoteProof
	voteProof := convertDataToVoteProof(vote.Proof, vote.EncryptedVote, vote.VoteCommitment)

	// Verify the proof
	valid := crypto.VerifyVoteProof(voteProof, election.AuthorityPublicKey)

	return valid, nil
}

// GetVote retrieves a vote by ID
func (s *VotingService) GetVote(voteID string) (*models.Vote, error) {
	vote, err := s.storage.GetVote(voteID)
	if err != nil {
		return nil, fmt.Errorf("vote not found: %w", err)
	}
	return vote, nil
}

// ListVotes lists all votes for an election
func (s *VotingService) ListVotes(electionID string) ([]*models.Vote, error) {
	votes, err := s.storage.ListVotes(electionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list votes: %w", err)
	}
	return votes, nil
}

// Helper functions

func convertVoteProofToData(proof *crypto.VoteProof) *models.VoteProofData {
	data := &models.VoteProofData{}

	if proof.ProofZero != nil {
		data.ProofZero = &models.SchnorrProofData{
			Challenge:  proof.ProofZero.Challenge.String(),
			Response:   proof.ProofZero.Response.String(),
			Commitment: crypto.SerializePoint(proof.ProofZero.Commitment),
		}
	}

	if proof.ProofOne != nil {
		data.ProofOne = &models.SchnorrProofData{
			Challenge:  proof.ProofOne.Challenge.String(),
			Response:   proof.ProofOne.Response.String(),
			Commitment: crypto.SerializePoint(proof.ProofOne.Commitment),
		}
	}

	return data
}

func convertDataToVoteProof(data *models.VoteProofData, encryptedVote crypto.ElGamalCiphertext, commitment crypto.Commitment) *crypto.VoteProof {
	proof := &crypto.VoteProof{
		EncryptedVote:  encryptedVote,
		VoteCommitment: commitment,
	}

	if data.ProofZero != nil {
		challenge, _ := new(big.Int).SetString(data.ProofZero.Challenge, 10)
		response, _ := new(big.Int).SetString(data.ProofZero.Response, 10)
		commitmentPoint, _ := crypto.DeserializePoint(data.ProofZero.Commitment)

		proof.ProofZero = &crypto.SchnorrProof{
			Challenge:  challenge,
			Response:   response,
			Commitment: commitmentPoint,
		}
	}

	if data.ProofOne != nil {
		challenge, _ := new(big.Int).SetString(data.ProofOne.Challenge, 10)
		response, _ := new(big.Int).SetString(data.ProofOne.Response, 10)
		commitmentPoint, _ := crypto.DeserializePoint(data.ProofOne.Commitment)

		proof.ProofOne = &crypto.SchnorrProof{
			Challenge:  challenge,
			Response:   response,
			Commitment: commitmentPoint,
		}
	}

	return proof
}
