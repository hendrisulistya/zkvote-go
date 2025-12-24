package storage

import (
	"fmt"
	"math/big"
	"strings"
)

// adaptQuery adapts SQL queries for different database drivers
func (s *SQLStorage) adaptQuery(query string) string {
	switch s.driverName {
	case "postgres", "pgx":
		// PostgreSQL uses $1, $2, etc. instead of ?
		return convertToPostgresPlaceholders(query)
	case "mysql":
		// MySQL uses ? (same as SQLite)
		// But needs different UPSERT syntax
		query = strings.Replace(query, "ON CONFLICT", "ON DUPLICATE KEY UPDATE", 1)
		if strings.Contains(query, "excluded.") {
			// MySQL doesn't have excluded, use VALUES()
			query = strings.ReplaceAll(query, "excluded.", "VALUES(")
			query = strings.ReplaceAll(query, " = excluded.", " = VALUES(")
			// Close VALUES() properly
			lines := strings.Split(query, "\n")
			for i, line := range lines {
				if strings.Contains(line, "VALUES(") && !strings.Contains(line, ")") {
					lines[i] = line + ")"
				}
			}
			query = strings.Join(lines, "\n")
		}
		return query
	default:
		// SQLite uses ? and supports ON CONFLICT
		return query
	}
}

// convertToPostgresPlaceholders converts ? to $1, $2, etc.
func convertToPostgresPlaceholders(query string) string {
	var result strings.Builder
	placeholderNum := 1

	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			result.WriteString(fmt.Sprintf("$%d", placeholderNum))
			placeholderNum++
		} else {
			result.WriteByte(query[i])
		}
	}

	return result.String()
}

// getSchema returns the appropriate schema for the database driver
func getSchema(driverName string) string {
	baseSchema := `
-- Elections table
CREATE TABLE IF NOT EXISTS elections (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    candidates TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status TEXT NOT NULL,
    authority_public_key_x TEXT NOT NULL,
    authority_public_key_y TEXT NOT NULL,
    h_x TEXT NOT NULL,
    h_y TEXT NOT NULL,
    results TEXT,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_elections_status ON elections(status);
CREATE INDEX IF NOT EXISTS idx_elections_start_time ON elections(start_time);
CREATE INDEX IF NOT EXISTS idx_elections_end_time ON elections(end_time);

-- Voters table
CREATE TABLE IF NOT EXISTS voters (
    id TEXT PRIMARY KEY,
    election_id TEXT NOT NULL,
    public_key_x TEXT,
    public_key_y TEXT,
    identity_type TEXT NOT NULL,
    public_credential TEXT NOT NULL,
    identity_metadata TEXT,
    registered_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    has_voted BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_voters_election ON voters(election_id);
CREATE INDEX IF NOT EXISTS idx_voters_has_voted ON voters(has_voted);

-- Votes table
CREATE TABLE IF NOT EXISTS votes (
    id TEXT PRIMARY KEY,
    election_id TEXT NOT NULL,
    voter_id TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    encrypted_vote_c1_x TEXT NOT NULL,
    encrypted_vote_c1_y TEXT NOT NULL,
    encrypted_vote_c2_x TEXT NOT NULL,
    encrypted_vote_c2_y TEXT NOT NULL,
    commitment_c_x TEXT NOT NULL,
    commitment_c_y TEXT NOT NULL,
    proof_data TEXT NOT NULL,
    identity_signature BLOB,
    candidate_index INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_votes_election ON votes(election_id);
CREATE INDEX IF NOT EXISTS idx_votes_voter ON votes(voter_id);
CREATE INDEX IF NOT EXISTS idx_votes_timestamp ON votes(timestamp);

-- Tallies table
CREATE TABLE IF NOT EXISTS tallies (
    election_id TEXT PRIMARY KEY,
    results TEXT NOT NULL,
    total_votes INTEGER NOT NULL,
    computed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aggregated_c1_x TEXT NOT NULL,
    aggregated_c1_y TEXT NOT NULL,
    aggregated_c2_x TEXT NOT NULL,
    aggregated_c2_y TEXT NOT NULL
);

-- Metadata table
CREATE TABLE IF NOT EXISTS schema_metadata (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`

	switch driverName {
	case "postgres", "pgx":
		// PostgreSQL specific adjustments
		schema := strings.ReplaceAll(baseSchema, "TEXT PRIMARY KEY", "VARCHAR(255) PRIMARY KEY")
		schema = strings.ReplaceAll(schema, "TEXT NOT NULL", "TEXT NOT NULL")
		schema = strings.ReplaceAll(schema, "BOOLEAN", "BOOLEAN")
		schema = strings.ReplaceAll(schema, "BLOB", "BYTEA")
		return schema

	case "mysql":
		// MySQL specific adjustments
		schema := strings.ReplaceAll(baseSchema, "TEXT PRIMARY KEY", "VARCHAR(255) PRIMARY KEY")
		schema = strings.ReplaceAll(schema, "BOOLEAN", "TINYINT(1)")
		schema = strings.ReplaceAll(schema, "BLOB", "BLOB")
		schema = strings.ReplaceAll(schema, "IF NOT EXISTS", "")
		return schema

	default:
		// SQLite (default)
		return baseSchema
	}
}

// parseBigInt parses a string to big.Int
func parseBigInt(s string) *big.Int {
	n := new(big.Int)
	n.SetString(s, 10)
	return n
}
