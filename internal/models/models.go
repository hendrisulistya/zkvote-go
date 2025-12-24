package models

import (
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
)

// Election represents a voting election
type Election struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Candidates  []string  `json:"candidates"`
	CreatedAt   time.Time `json:"created_at"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Status      string    `json:"status"` // "pending", "active", "closed", "tallied"

	// Cryptographic parameters
	AuthorityPublicKey crypto.Point `json:"authority_public_key"`
	H                  crypto.Point `json:"h"` // Second generator for Pedersen commitments

	// Results (only available after tallying)
	Results map[int]int64 `json:"results,omitempty"`
}

// Voter represents a registered voter
type Voter struct {
	ID           string       `json:"id"`
	ElectionID   string       `json:"election_id"`
	PublicKey    crypto.Point `json:"public_key"` // For backward compatibility
	RegisteredAt time.Time    `json:"registered_at"`
	HasVoted     bool         `json:"has_voted"`

	// New fields for identity-agnostic system
	IdentityType     string                 `json:"identity_type"`               // "keypair", "biometric:fingerprint", etc.
	PublicCredential string                 `json:"public_credential"`           // Public part of identity
	IdentityMetadata map[string]interface{} `json:"identity_metadata,omitempty"` // Additional metadata
}

// Vote represents a cast vote
type Vote struct {
	ID         string    `json:"id"`
	ElectionID string    `json:"election_id"`
	VoterID    string    `json:"voter_id"`
	Timestamp  time.Time `json:"timestamp"`

	// Encrypted vote and proof
	EncryptedVote  crypto.ElGamalCiphertext `json:"encrypted_vote"`
	VoteCommitment crypto.Commitment        `json:"vote_commitment"`
	Proof          *VoteProofData           `json:"proof"`

	// Identity signature (proves voter has access to their identity)
	IdentitySignature []byte `json:"identity_signature,omitempty"`

	// Candidate index (encrypted, not revealed until tally)
	CandidateIndex int `json:"-"` // Not serialized
}

// VoteProofData represents the serializable proof data
type VoteProofData struct {
	ProofZero *SchnorrProofData `json:"proof_zero,omitempty"`
	ProofOne  *SchnorrProofData `json:"proof_one,omitempty"`
}

// SchnorrProofData represents serializable Schnorr proof
type SchnorrProofData struct {
	Challenge  string `json:"challenge"`
	Response   string `json:"response"`
	Commitment string `json:"commitment"`
}

// Tally represents the final tally of an election
type Tally struct {
	ElectionID           string                   `json:"election_id"`
	Results              map[int]int64            `json:"results"` // candidate index -> vote count
	TotalVotes           int64                    `json:"total_votes"`
	ComputedAt           time.Time                `json:"computed_at"`
	AggregatedCiphertext crypto.ElGamalCiphertext `json:"aggregated_ciphertext"`
}

// RegistrationRequest represents a voter registration request
type RegistrationRequest struct {
	PublicKey        string                 `json:"public_key"` // Deprecated, use PublicCredential
	PublicCredential string                 `json:"public_credential"`
	IdentityType     string                 `json:"identity_type"`
	IdentityMetadata map[string]interface{} `json:"identity_metadata,omitempty"`
}

// VoteRequest represents a vote casting request
type VoteRequest struct {
	VoterID           string `json:"voter_id"`
	CandidateIndex    int    `json:"candidate_index"`
	VoterPublicKey    string `json:"voter_public_key"` // Deprecated
	IdentitySignature []byte `json:"identity_signature,omitempty"`
}

// CreateElectionRequest represents a request to create an election
type CreateElectionRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Candidates  []string  `json:"candidates"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
}

// ElectionResponse represents an election response
type ElectionResponse struct {
	Election *Election `json:"election"`
	Message  string    `json:"message,omitempty"`
}

// VoteResponse represents a vote response
type VoteResponse struct {
	Vote    *Vote  `json:"vote"`
	Message string `json:"message,omitempty"`
}

// TallyResponse represents a tally response
type TallyResponse struct {
	Tally   *Tally `json:"tally"`
	Message string `json:"message,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}
