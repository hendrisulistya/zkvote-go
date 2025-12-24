package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/JoSoft/zkvote/internal/models"
)

// Storage defines the interface for data persistence
type Storage interface {
	// Elections
	SaveElection(election *models.Election) error
	GetElection(id string) (*models.Election, error)
	ListElections() ([]*models.Election, error)
	UpdateElection(election *models.Election) error

	// Voters
	SaveVoter(voter *models.Voter) error
	GetVoter(electionID, voterID string) (*models.Voter, error)
	ListVoters(electionID string) ([]*models.Voter, error)
	UpdateVoter(voter *models.Voter) error

	// Votes
	SaveVote(vote *models.Vote) error
	GetVote(id string) (*models.Vote, error)
	ListVotes(electionID string) ([]*models.Vote, error)

	// Tally
	SaveTally(tally *models.Tally) error
	GetTally(electionID string) (*models.Tally, error)
}

// FileStorage implements Storage using JSON files
type FileStorage struct {
	dataDir string
	mu      sync.RWMutex
}

// NewFileStorage creates a new file-based storage
func NewFileStorage(dataDir string) (*FileStorage, error) {
	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Create subdirectories
	subdirs := []string{"elections", "voters", "votes", "tallies"}
	for _, subdir := range subdirs {
		path := filepath.Join(dataDir, subdir)
		if err := os.MkdirAll(path, 0755); err != nil {
			return nil, fmt.Errorf("failed to create subdirectory %s: %w", subdir, err)
		}
	}

	return &FileStorage{
		dataDir: dataDir,
	}, nil
}

// SaveElection saves an election to disk
func (fs *FileStorage) SaveElection(election *models.Election) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	path := filepath.Join(fs.dataDir, "elections", election.ID+".json")
	return fs.writeJSON(path, election)
}

// GetElection retrieves an election from disk
func (fs *FileStorage) GetElection(id string) (*models.Election, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	path := filepath.Join(fs.dataDir, "elections", id+".json")
	var election models.Election
	if err := fs.readJSON(path, &election); err != nil {
		return nil, err
	}
	return &election, nil
}

// ListElections lists all elections
func (fs *FileStorage) ListElections() ([]*models.Election, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	dir := filepath.Join(fs.dataDir, "elections")
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var elections []*models.Election
	for _, file := range files {
		if filepath.Ext(file.Name()) != ".json" {
			continue
		}

		var election models.Election
		path := filepath.Join(dir, file.Name())
		if err := fs.readJSON(path, &election); err != nil {
			continue // Skip invalid files
		}
		elections = append(elections, &election)
	}

	return elections, nil
}

// UpdateElection updates an existing election
func (fs *FileStorage) UpdateElection(election *models.Election) error {
	return fs.SaveElection(election)
}

// SaveVoter saves a voter to disk
func (fs *FileStorage) SaveVoter(voter *models.Voter) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	path := filepath.Join(fs.dataDir, "voters", voter.ElectionID+"_"+voter.ID+".json")
	return fs.writeJSON(path, voter)
}

// GetVoter retrieves a voter from disk
func (fs *FileStorage) GetVoter(electionID, voterID string) (*models.Voter, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	path := filepath.Join(fs.dataDir, "voters", electionID+"_"+voterID+".json")
	var voter models.Voter
	if err := fs.readJSON(path, &voter); err != nil {
		return nil, err
	}
	return &voter, nil
}

// ListVoters lists all voters for an election
func (fs *FileStorage) ListVoters(electionID string) ([]*models.Voter, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	dir := filepath.Join(fs.dataDir, "voters")
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var voters []*models.Voter
	prefix := electionID + "_"
	for _, file := range files {
		if !filepath.HasPrefix(file.Name(), prefix) {
			continue
		}

		var voter models.Voter
		path := filepath.Join(dir, file.Name())
		if err := fs.readJSON(path, &voter); err != nil {
			continue
		}
		voters = append(voters, &voter)
	}

	return voters, nil
}

// UpdateVoter updates an existing voter
func (fs *FileStorage) UpdateVoter(voter *models.Voter) error {
	return fs.SaveVoter(voter)
}

// SaveVote saves a vote to disk
func (fs *FileStorage) SaveVote(vote *models.Vote) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	path := filepath.Join(fs.dataDir, "votes", vote.ID+".json")
	return fs.writeJSON(path, vote)
}

// GetVote retrieves a vote from disk
func (fs *FileStorage) GetVote(id string) (*models.Vote, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	path := filepath.Join(fs.dataDir, "votes", id+".json")
	var vote models.Vote
	if err := fs.readJSON(path, &vote); err != nil {
		return nil, err
	}
	return &vote, nil
}

// ListVotes lists all votes for an election
func (fs *FileStorage) ListVotes(electionID string) ([]*models.Vote, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	dir := filepath.Join(fs.dataDir, "votes")
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var votes []*models.Vote
	for _, file := range files {
		if filepath.Ext(file.Name()) != ".json" {
			continue
		}

		var vote models.Vote
		path := filepath.Join(dir, file.Name())
		if err := fs.readJSON(path, &vote); err != nil {
			continue
		}

		if vote.ElectionID == electionID {
			votes = append(votes, &vote)
		}
	}

	return votes, nil
}

// SaveTally saves a tally to disk
func (fs *FileStorage) SaveTally(tally *models.Tally) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	path := filepath.Join(fs.dataDir, "tallies", tally.ElectionID+".json")
	return fs.writeJSON(path, tally)
}

// GetTally retrieves a tally from disk
func (fs *FileStorage) GetTally(electionID string) (*models.Tally, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	path := filepath.Join(fs.dataDir, "tallies", electionID+".json")
	var tally models.Tally
	if err := fs.readJSON(path, &tally); err != nil {
		return nil, err
	}
	return &tally, nil
}

// Helper functions

func (fs *FileStorage) writeJSON(path string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

func (fs *FileStorage) readJSON(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("not found")
		}
		return fmt.Errorf("failed to read file: %w", err)
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return nil
}
