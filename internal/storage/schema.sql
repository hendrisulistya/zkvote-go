-- SQLite/PostgreSQL/MySQL compatible schema for ZK Vote

-- Elections table
CREATE TABLE IF NOT EXISTS elections (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    candidates TEXT NOT NULL, -- JSON array
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'active', 'closed', 'tallied')),
    authority_public_key_x TEXT NOT NULL,
    authority_public_key_y TEXT NOT NULL,
    h_x TEXT NOT NULL,
    h_y TEXT NOT NULL,
    results TEXT, -- JSON object, nullable
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_elections_status ON elections(status);
CREATE INDEX IF NOT EXISTS idx_elections_start_time ON elections(start_time);
CREATE INDEX IF NOT EXISTS idx_elections_end_time ON elections(end_time);

-- Voters table
CREATE TABLE IF NOT EXISTS voters (
    id TEXT PRIMARY KEY,
    election_id TEXT NOT NULL,
    public_key_x TEXT, -- For backward compatibility
    public_key_y TEXT, -- For backward compatibility
    identity_type TEXT NOT NULL,
    public_credential TEXT NOT NULL,
    identity_metadata TEXT, -- JSON object
    registered_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    has_voted BOOLEAN NOT NULL DEFAULT FALSE,
    FOREIGN KEY (election_id) REFERENCES elections(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_voters_election ON voters(election_id);
CREATE INDEX IF NOT EXISTS idx_voters_has_voted ON voters(has_voted);
CREATE UNIQUE INDEX IF NOT EXISTS idx_voters_election_credential ON voters(election_id, public_credential);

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
    proof_data TEXT NOT NULL, -- JSON object
    identity_signature BLOB,
    candidate_index INTEGER NOT NULL,
    FOREIGN KEY (election_id) REFERENCES elections(id) ON DELETE CASCADE,
    FOREIGN KEY (voter_id) REFERENCES voters(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_votes_election ON votes(election_id);
CREATE INDEX IF NOT EXISTS idx_votes_voter ON votes(voter_id);
CREATE INDEX IF NOT EXISTS idx_votes_timestamp ON votes(timestamp);

-- Tallies table
CREATE TABLE IF NOT EXISTS tallies (
    election_id TEXT PRIMARY KEY,
    results TEXT NOT NULL, -- JSON object
    total_votes INTEGER NOT NULL,
    computed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    aggregated_c1_x TEXT NOT NULL,
    aggregated_c1_y TEXT NOT NULL,
    aggregated_c2_x TEXT NOT NULL,
    aggregated_c2_y TEXT NOT NULL,
    FOREIGN KEY (election_id) REFERENCES elections(id) ON DELETE CASCADE
);

-- Metadata table for schema versioning
CREATE TABLE IF NOT EXISTS schema_metadata (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT OR IGNORE INTO schema_metadata (key, value) VALUES ('version', '1');
INSERT OR IGNORE INTO schema_metadata (key, value) VALUES ('created_at', CURRENT_TIMESTAMP);
