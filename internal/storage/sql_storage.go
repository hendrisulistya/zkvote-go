package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/models"
)

// SQLStorage implements Storage using SQL databases (SQLite, PostgreSQL, MySQL)
type SQLStorage struct {
	db         *sql.DB
	driverName string
}

// NewSQLStorage creates a new SQL-based storage
func NewSQLStorage(driverName, dataSourceName string) (*SQLStorage, error) {
	db, err := sql.Open(driverName, dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	storage := &SQLStorage{
		db:         db,
		driverName: driverName,
	}

	// Initialize schema
	if err := storage.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return storage, nil
}

// Close closes the database connection
func (s *SQLStorage) Close() error {
	return s.db.Close()
}

// initSchema creates the database schema
func (s *SQLStorage) initSchema() error {
	// Read schema file
	schema := getSchema(s.driverName)

	_, err := s.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	return nil
}

// SaveElection saves an election to the database
func (s *SQLStorage) SaveElection(election *models.Election) error {
	candidatesJSON, err := json.Marshal(election.Candidates)
	if err != nil {
		return fmt.Errorf("failed to marshal candidates: %w", err)
	}

	var resultsJSON []byte
	if election.Results != nil {
		resultsJSON, err = json.Marshal(election.Results)
		if err != nil {
			return fmt.Errorf("failed to marshal results: %w", err)
		}
	}

	query := `
		INSERT INTO elections (
			id, title, description, candidates, created_at, start_time, end_time, status,
			authority_public_key_x, authority_public_key_y, h_x, h_y, results, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			description = excluded.description,
			status = excluded.status,
			results = excluded.results,
			updated_at = excluded.updated_at
	`

	// Adjust query for different databases
	query = s.adaptQuery(query)

	_, err = s.db.Exec(query,
		election.ID,
		election.Title,
		election.Description,
		string(candidatesJSON),
		election.CreatedAt,
		election.StartTime,
		election.EndTime,
		election.Status,
		election.AuthorityPublicKey.X.String(),
		election.AuthorityPublicKey.Y.String(),
		election.H.X.String(),
		election.H.Y.String(),
		string(resultsJSON),
		time.Now(),
	)

	return err
}

// GetElection retrieves an election from the database
func (s *SQLStorage) GetElection(id string) (*models.Election, error) {
	query := `
		SELECT id, title, description, candidates, created_at, start_time, end_time, status,
			authority_public_key_x, authority_public_key_y, h_x, h_y, results
		FROM elections
		WHERE id = ?
	`
	query = s.adaptQuery(query)

	var election models.Election
	var candidatesJSON, resultsJSON sql.NullString
	var authPubKeyX, authPubKeyY, hX, hY string

	err := s.db.QueryRow(query, id).Scan(
		&election.ID,
		&election.Title,
		&election.Description,
		&candidatesJSON,
		&election.CreatedAt,
		&election.StartTime,
		&election.EndTime,
		&election.Status,
		&authPubKeyX,
		&authPubKeyY,
		&hX,
		&hY,
		&resultsJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}

	// Parse JSON fields
	if err := json.Unmarshal([]byte(candidatesJSON.String), &election.Candidates); err != nil {
		return nil, fmt.Errorf("failed to unmarshal candidates: %w", err)
	}

	if resultsJSON.Valid && resultsJSON.String != "" {
		if err := json.Unmarshal([]byte(resultsJSON.String), &election.Results); err != nil {
			return nil, fmt.Errorf("failed to unmarshal results: %w", err)
		}
	}

	// Parse points
	election.AuthorityPublicKey = crypto.Point{
		X: parseBigInt(authPubKeyX),
		Y: parseBigInt(authPubKeyY),
	}
	election.H = crypto.Point{
		X: parseBigInt(hX),
		Y: parseBigInt(hY),
	}

	return &election, nil
}

// ListElections lists all elections
func (s *SQLStorage) ListElections() ([]*models.Election, error) {
	query := `
		SELECT id, title, description, candidates, created_at, start_time, end_time, status,
			authority_public_key_x, authority_public_key_y, h_x, h_y, results
		FROM elections
		ORDER BY created_at DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var elections []*models.Election
	for rows.Next() {
		var election models.Election
		var candidatesJSON, resultsJSON sql.NullString
		var authPubKeyX, authPubKeyY, hX, hY string

		err := rows.Scan(
			&election.ID,
			&election.Title,
			&election.Description,
			&candidatesJSON,
			&election.CreatedAt,
			&election.StartTime,
			&election.EndTime,
			&election.Status,
			&authPubKeyX,
			&authPubKeyY,
			&hX,
			&hY,
			&resultsJSON,
		)
		if err != nil {
			continue
		}

		// Parse JSON
		json.Unmarshal([]byte(candidatesJSON.String), &election.Candidates)
		if resultsJSON.Valid {
			json.Unmarshal([]byte(resultsJSON.String), &election.Results)
		}

		// Parse points
		election.AuthorityPublicKey = crypto.Point{
			X: parseBigInt(authPubKeyX),
			Y: parseBigInt(authPubKeyY),
		}
		election.H = crypto.Point{
			X: parseBigInt(hX),
			Y: parseBigInt(hY),
		}

		elections = append(elections, &election)
	}

	return elections, nil
}

// UpdateElection updates an existing election
func (s *SQLStorage) UpdateElection(election *models.Election) error {
	return s.SaveElection(election)
}

// SaveVoter saves a voter to the database
func (s *SQLStorage) SaveVoter(voter *models.Voter) error {
	metadataJSON, _ := json.Marshal(voter.IdentityMetadata)

	query := `
		INSERT INTO voters (
			id, election_id, public_key_x, public_key_y, identity_type, 
			public_credential, identity_metadata, registered_at, has_voted
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			has_voted = excluded.has_voted
	`
	query = s.adaptQuery(query)

	_, err := s.db.Exec(query,
		voter.ID,
		voter.ElectionID,
		voter.PublicKey.X.String(),
		voter.PublicKey.Y.String(),
		voter.IdentityType,
		voter.PublicCredential,
		string(metadataJSON),
		voter.RegisteredAt,
		voter.HasVoted,
	)

	return err
}

// GetVoter retrieves a voter from the database
func (s *SQLStorage) GetVoter(electionID, voterID string) (*models.Voter, error) {
	query := `
		SELECT id, election_id, public_key_x, public_key_y, identity_type,
			public_credential, identity_metadata, registered_at, has_voted
		FROM voters
		WHERE election_id = ? AND id = ?
	`
	query = s.adaptQuery(query)

	var voter models.Voter
	var pubKeyX, pubKeyY string
	var metadataJSON sql.NullString

	err := s.db.QueryRow(query, electionID, voterID).Scan(
		&voter.ID,
		&voter.ElectionID,
		&pubKeyX,
		&pubKeyY,
		&voter.IdentityType,
		&voter.PublicCredential,
		&metadataJSON,
		&voter.RegisteredAt,
		&voter.HasVoted,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}

	voter.PublicKey = crypto.Point{
		X: parseBigInt(pubKeyX),
		Y: parseBigInt(pubKeyY),
	}

	if metadataJSON.Valid {
		json.Unmarshal([]byte(metadataJSON.String), &voter.IdentityMetadata)
	}

	return &voter, nil
}

// ListVoters lists all voters for an election
func (s *SQLStorage) ListVoters(electionID string) ([]*models.Voter, error) {
	query := `
		SELECT id, election_id, public_key_x, public_key_y, identity_type,
			public_credential, identity_metadata, registered_at, has_voted
		FROM voters
		WHERE election_id = ?
		ORDER BY registered_at
	`
	query = s.adaptQuery(query)

	rows, err := s.db.Query(query, electionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var voters []*models.Voter
	for rows.Next() {
		var voter models.Voter
		var pubKeyX, pubKeyY string
		var metadataJSON sql.NullString

		err := rows.Scan(
			&voter.ID,
			&voter.ElectionID,
			&pubKeyX,
			&pubKeyY,
			&voter.IdentityType,
			&voter.PublicCredential,
			&metadataJSON,
			&voter.RegisteredAt,
			&voter.HasVoted,
		)
		if err != nil {
			continue
		}

		voter.PublicKey = crypto.Point{
			X: parseBigInt(pubKeyX),
			Y: parseBigInt(pubKeyY),
		}

		if metadataJSON.Valid {
			json.Unmarshal([]byte(metadataJSON.String), &voter.IdentityMetadata)
		}

		voters = append(voters, &voter)
	}

	return voters, nil
}

// UpdateVoter updates an existing voter
func (s *SQLStorage) UpdateVoter(voter *models.Voter) error {
	return s.SaveVoter(voter)
}

// SaveVote saves a vote to the database
func (s *SQLStorage) SaveVote(vote *models.Vote) error {
	proofJSON, err := json.Marshal(vote.Proof)
	if err != nil {
		return fmt.Errorf("failed to marshal proof: %w", err)
	}

	query := `
		INSERT INTO votes (
			id, election_id, voter_id, timestamp,
			encrypted_vote_c1_x, encrypted_vote_c1_y, encrypted_vote_c2_x, encrypted_vote_c2_y,
			commitment_c_x, commitment_c_y, proof_data, identity_signature, candidate_index
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	query = s.adaptQuery(query)

	_, err = s.db.Exec(query,
		vote.ID,
		vote.ElectionID,
		vote.VoterID,
		vote.Timestamp,
		vote.EncryptedVote.C1.X.String(),
		vote.EncryptedVote.C1.Y.String(),
		vote.EncryptedVote.C2.X.String(),
		vote.EncryptedVote.C2.Y.String(),
		vote.VoteCommitment.C.X.String(),
		vote.VoteCommitment.C.Y.String(),
		string(proofJSON),
		vote.IdentitySignature,
		vote.CandidateIndex,
	)

	return err
}

// GetVote retrieves a vote from the database
func (s *SQLStorage) GetVote(id string) (*models.Vote, error) {
	query := `
		SELECT id, election_id, voter_id, timestamp,
			encrypted_vote_c1_x, encrypted_vote_c1_y, encrypted_vote_c2_x, encrypted_vote_c2_y,
			commitment_c_x, commitment_c_y, proof_data, identity_signature, candidate_index
		FROM votes
		WHERE id = ?
	`
	query = s.adaptQuery(query)

	var vote models.Vote
	var c1x, c1y, c2x, c2y, cx, cy string
	var proofJSON string
	var signature sql.NullString

	err := s.db.QueryRow(query, id).Scan(
		&vote.ID,
		&vote.ElectionID,
		&vote.VoterID,
		&vote.Timestamp,
		&c1x, &c1y, &c2x, &c2y,
		&cx, &cy,
		&proofJSON,
		&signature,
		&vote.CandidateIndex,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}

	// Parse encrypted vote
	vote.EncryptedVote = crypto.ElGamalCiphertext{
		C1: crypto.Point{X: parseBigInt(c1x), Y: parseBigInt(c1y)},
		C2: crypto.Point{X: parseBigInt(c2x), Y: parseBigInt(c2y)},
	}

	// Parse commitment
	vote.VoteCommitment = crypto.Commitment{
		C: crypto.Point{X: parseBigInt(cx), Y: parseBigInt(cy)},
	}

	// Parse proof
	json.Unmarshal([]byte(proofJSON), &vote.Proof)

	if signature.Valid {
		vote.IdentitySignature = []byte(signature.String)
	}

	return &vote, nil
}

// ListVotes lists all votes for an election
func (s *SQLStorage) ListVotes(electionID string) ([]*models.Vote, error) {
	query := `
		SELECT id, election_id, voter_id, timestamp,
			encrypted_vote_c1_x, encrypted_vote_c1_y, encrypted_vote_c2_x, encrypted_vote_c2_y,
			commitment_c_x, commitment_c_y, proof_data, identity_signature, candidate_index
		FROM votes
		WHERE election_id = ?
		ORDER BY timestamp
	`
	query = s.adaptQuery(query)

	rows, err := s.db.Query(query, electionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var votes []*models.Vote
	for rows.Next() {
		var vote models.Vote
		var c1x, c1y, c2x, c2y, cx, cy string
		var proofJSON string
		var signature sql.NullString

		err := rows.Scan(
			&vote.ID,
			&vote.ElectionID,
			&vote.VoterID,
			&vote.Timestamp,
			&c1x, &c1y, &c2x, &c2y,
			&cx, &cy,
			&proofJSON,
			&signature,
			&vote.CandidateIndex,
		)
		if err != nil {
			continue
		}

		vote.EncryptedVote = crypto.ElGamalCiphertext{
			C1: crypto.Point{X: parseBigInt(c1x), Y: parseBigInt(c1y)},
			C2: crypto.Point{X: parseBigInt(c2x), Y: parseBigInt(c2y)},
		}
		vote.VoteCommitment = crypto.Commitment{
			C: crypto.Point{X: parseBigInt(cx), Y: parseBigInt(cy)},
		}
		json.Unmarshal([]byte(proofJSON), &vote.Proof)

		if signature.Valid {
			vote.IdentitySignature = []byte(signature.String)
		}

		votes = append(votes, &vote)
	}

	return votes, nil
}

// SaveTally saves a tally to the database
func (s *SQLStorage) SaveTally(tally *models.Tally) error {
	resultsJSON, err := json.Marshal(tally.Results)
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	query := `
		INSERT INTO tallies (
			election_id, results, total_votes, computed_at,
			aggregated_c1_x, aggregated_c1_y, aggregated_c2_x, aggregated_c2_y
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(election_id) DO UPDATE SET
			results = excluded.results,
			total_votes = excluded.total_votes,
			computed_at = excluded.computed_at,
			aggregated_c1_x = excluded.aggregated_c1_x,
			aggregated_c1_y = excluded.aggregated_c1_y,
			aggregated_c2_x = excluded.aggregated_c2_x,
			aggregated_c2_y = excluded.aggregated_c2_y
	`
	query = s.adaptQuery(query)

	_, err = s.db.Exec(query,
		tally.ElectionID,
		string(resultsJSON),
		tally.TotalVotes,
		tally.ComputedAt,
		tally.AggregatedCiphertext.C1.X.String(),
		tally.AggregatedCiphertext.C1.Y.String(),
		tally.AggregatedCiphertext.C2.X.String(),
		tally.AggregatedCiphertext.C2.Y.String(),
	)

	return err
}

// GetTally retrieves a tally from the database
func (s *SQLStorage) GetTally(electionID string) (*models.Tally, error) {
	query := `
		SELECT election_id, results, total_votes, computed_at,
			aggregated_c1_x, aggregated_c1_y, aggregated_c2_x, aggregated_c2_y
		FROM tallies
		WHERE election_id = ?
	`
	query = s.adaptQuery(query)

	var tally models.Tally
	var resultsJSON string
	var c1x, c1y, c2x, c2y string

	err := s.db.QueryRow(query, electionID).Scan(
		&tally.ElectionID,
		&resultsJSON,
		&tally.TotalVotes,
		&tally.ComputedAt,
		&c1x, &c1y, &c2x, &c2y,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(resultsJSON), &tally.Results)

	tally.AggregatedCiphertext = crypto.ElGamalCiphertext{
		C1: crypto.Point{X: parseBigInt(c1x), Y: parseBigInt(c1y)},
		C2: crypto.Point{X: parseBigInt(c2x), Y: parseBigInt(c2y)},
	}

	return &tally, nil
}
