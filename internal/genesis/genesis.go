package genesis

import (
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
)

// ElectionGenesis represents the genesis block for a distributed election
type ElectionGenesis struct {
	// Core election data
	ElectionID  string      `json:"election_id"`
	Version     string      `json:"version"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Candidates  []Candidate `json:"candidates"`
	Nodes       []Node      `json:"nodes"`

	// Timeline (all in hours from genesis)
	Timeline Timeline `json:"timeline"`

	// Cryptographic parameters
	Crypto GenesisCrypto `json:"crypto"`

	// Metadata
	CreatedAt   time.Time          `json:"created_at"`
	GenesisHash string             `json:"genesis_hash"`
	Signatures  []TrusteeSignature `json:"signatures"`
}

// Candidate represents a candidate in the election
type Candidate struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Node represents a voting node
type Node struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	ExpectedVoters int    `json:"expected_voters"`
	Coordinator    string `json:"coordinator,omitempty"`
}

// Timeline represents the election timeline
type Timeline struct {
	// All durations in hours
	PreparationHours int `json:"preparation_hours"` // Genesis → Voting Start
	VotingHours      int `json:"voting_hours"`      // Voting duration
	AggregationHours int `json:"aggregation_hours"` // After voting ends

	// Calculated timestamps
	GenesisTime    time.Time `json:"genesis_time"`
	VotingStart    time.Time `json:"voting_start"`
	VotingEnd      time.Time `json:"voting_end"`
	AggregationEnd time.Time `json:"aggregation_end"`
}

// GenesisCrypto contains cryptographic parameters
type GenesisCrypto struct {
	Curve              string          `json:"curve"`
	AuthorityPublicKey crypto.Point    `json:"authority_public_key"`
	GeneratorH         crypto.Point    `json:"generator_h"`
	ThresholdScheme    ThresholdScheme `json:"threshold_scheme"`
}

// ThresholdScheme defines the threshold cryptography parameters
type ThresholdScheme struct {
	TotalTrustees     int           `json:"total_trustees"`     // e.g., 5
	RequiredThreshold int           `json:"required_threshold"` // e.g., 3
	Trustees          []TrusteeInfo `json:"trustees"`
}

// TrusteeInfo contains information about a trustee
type TrusteeInfo struct {
	ID        string       `json:"id"`
	Name      string       `json:"name"`
	Role      string       `json:"role"` // "internal" or "independent"
	PublicKey crypto.Point `json:"public_key"`
}

// TrusteeSignature represents a trustee's signature on the genesis block
type TrusteeSignature struct {
	TrusteeID string    `json:"trustee_id"`
	Signature []byte    `json:"signature"`
	Timestamp time.Time `json:"timestamp"`
}

// ElectionPhase represents the current phase of the election
type ElectionPhase string

const (
	PhasePreparation ElectionPhase = "PREPARATION"
	PhaseVoting      ElectionPhase = "VOTING"
	PhaseCollection  ElectionPhase = "COLLECTION"
	PhaseAggregation ElectionPhase = "AGGREGATION"
	PhaseCompleted   ElectionPhase = "COMPLETED"
)

// GetCurrentPhase returns the current phase based on the timeline
func (t *Timeline) GetCurrentPhase(now time.Time) ElectionPhase {
	if now.Before(t.VotingStart) {
		return PhasePreparation
	}
	if now.Before(t.VotingEnd) {
		return PhaseVoting
	}
	if now.Before(t.AggregationEnd) {
		return PhaseCollection
	}
	return PhaseCompleted
}

// CanVote returns true if voting is allowed at the given time
func (t *Timeline) CanVote(now time.Time) bool {
	return !now.Before(t.VotingStart) && now.Before(t.VotingEnd)
}

// TimeUntilVoting returns the duration until voting starts
func (t *Timeline) TimeUntilVoting(now time.Time) time.Duration {
	if now.After(t.VotingStart) {
		return 0
	}
	return t.VotingStart.Sub(now)
}

// TimeRemainingToVote returns the duration remaining to vote
func (t *Timeline) TimeRemainingToVote(now time.Time) time.Duration {
	if now.After(t.VotingEnd) {
		return 0
	}
	if now.Before(t.VotingStart) {
		return t.VotingEnd.Sub(t.VotingStart)
	}
	return t.VotingEnd.Sub(now)
}
