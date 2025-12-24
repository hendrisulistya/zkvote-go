package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/models"
	"github.com/JoSoft/zkvote/internal/storage"
)

// ElectionService handles election-related operations
type ElectionService struct {
	storage storage.Storage
}

// NewElectionService creates a new election service
func NewElectionService(storage storage.Storage) *ElectionService {
	return &ElectionService{
		storage: storage,
	}
}

// CreateElection creates a new election
func (s *ElectionService) CreateElection(title, description string, candidates []string, startTime, endTime time.Time) (*models.Election, *crypto.AuthorityKeys, error) {
	// Validate inputs
	if title == "" {
		return nil, nil, fmt.Errorf("title is required")
	}
	if len(candidates) < 2 {
		return nil, nil, fmt.Errorf("at least 2 candidates are required")
	}
	if endTime.Before(startTime) {
		return nil, nil, fmt.Errorf("end time must be after start time")
	}

	// Generate authority keys
	authorityKeys, err := crypto.GenerateAuthorityKeys()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate authority keys: %w", err)
	}

	// Generate election ID
	id, err := generateID()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate election ID: %w", err)
	}

	// Determine initial status
	now := time.Now()
	status := "pending"
	if now.After(startTime) && now.Before(endTime) {
		status = "active"
	} else if now.After(endTime) {
		status = "closed"
	}

	election := &models.Election{
		ID:                 id,
		Title:              title,
		Description:        description,
		Candidates:         candidates,
		CreatedAt:          now,
		StartTime:          startTime,
		EndTime:            endTime,
		Status:             status,
		AuthorityPublicKey: authorityKeys.PublicKey,
		H:                  authorityKeys.H,
	}

	if err := s.storage.SaveElection(election); err != nil {
		return nil, nil, fmt.Errorf("failed to save election: %w", err)
	}

	return election, authorityKeys, nil
}

// GetElection retrieves an election by ID
func (s *ElectionService) GetElection(id string) (*models.Election, error) {
	election, err := s.storage.GetElection(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get election: %w", err)
	}

	// Update status based on current time
	s.updateElectionStatus(election)

	return election, nil
}

// ListElections lists all elections
func (s *ElectionService) ListElections() ([]*models.Election, error) {
	elections, err := s.storage.ListElections()
	if err != nil {
		return nil, fmt.Errorf("failed to list elections: %w", err)
	}

	// Update statuses
	for _, election := range elections {
		s.updateElectionStatus(election)
	}

	return elections, nil
}

// RegisterVoter registers a new voter for an election
func (s *ElectionService) RegisterVoter(electionID string, publicKey crypto.Point) (*models.Voter, error) {
	// Get election
	election, err := s.storage.GetElection(electionID)
	if err != nil {
		return nil, fmt.Errorf("election not found: %w", err)
	}

	// Check if election is in valid state for registration
	if election.Status == "closed" || election.Status == "tallied" {
		return nil, fmt.Errorf("election is closed for registration")
	}

	// Validate public key is on curve
	if !crypto.IsValidPoint(publicKey) {
		return nil, fmt.Errorf("invalid public key")
	}

	// Generate voter ID
	voterID, err := generateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate voter ID: %w", err)
	}

	voter := &models.Voter{
		ID:           voterID,
		ElectionID:   electionID,
		PublicKey:    publicKey,
		RegisteredAt: time.Now(),
		HasVoted:     false,
	}

	if err := s.storage.SaveVoter(voter); err != nil {
		return nil, fmt.Errorf("failed to save voter: %w", err)
	}

	return voter, nil
}

// CloseElection closes an election for voting
func (s *ElectionService) CloseElection(id string) error {
	election, err := s.storage.GetElection(id)
	if err != nil {
		return fmt.Errorf("election not found: %w", err)
	}

	election.Status = "closed"
	if err := s.storage.UpdateElection(election); err != nil {
		return fmt.Errorf("failed to update election: %w", err)
	}

	return nil
}

// Helper functions

func (s *ElectionService) updateElectionStatus(election *models.Election) {
	now := time.Now()

	if election.Status == "tallied" {
		return // Don't change status if already tallied
	}

	if now.Before(election.StartTime) {
		election.Status = "pending"
	} else if now.After(election.EndTime) {
		election.Status = "closed"
	} else {
		election.Status = "active"
	}

	// Save updated status (ignore errors for status updates)
	_ = s.storage.UpdateElection(election)
}

func generateID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// IsValidPoint checks if a point is on the curve
func IsValidPoint(p crypto.Point) bool {
	curve := crypto.GetCurve()
	return curve.IsOnCurve(p.X, p.Y)
}
