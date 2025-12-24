# ZK Vote - Zero-Knowledge Voting System

A secure, privacy-preserving voting system built with Go, featuring zero-knowledge proofs for vote privacy and verifiability.

## Features

🔐 **Privacy-Preserving**: Votes are encrypted using ElGamal encryption  
🎯 **Zero-Knowledge Proofs**: Voters prove vote validity without revealing their choice  
✅ **Verifiable**: Anyone can verify election integrity without compromising privacy  
🔢 **Homomorphic Tallying**: Votes can be tallied without decryption  
🔑 **Identity-Agnostic**: Pluggable authentication system supporting keypairs, biometrics (fingerprint, facial), or custom methods  
🌐 **REST API**: Full HTTP API for integration with web/desktop applications  
💻 **CLI Interface**: Complete command-line interface for all operations  

## Architecture

- **Cryptography**: Pedersen commitments, ElGamal encryption, Schnorr proofs
- **Backend**: Go with modular service architecture
- **Storage**: SQL database support (SQLite, PostgreSQL, MySQL) with unified interface
- **API**: RESTful HTTP API built with Gin framework
- **CLI**: Command-line interface built with Cobra
- **Identity**: Pluggable authentication (keypairs, biometrics, custom providers)

## Installation

### Prerequisites

- Go 1.21 or higher

### Build from Source

```bash
# Clone the repository
git clone https://github.com/JoSoft/zkvote.git
cd zkvote

# Download dependencies
go mod download

# Build the binary
go build -o zkvote ./cmd/zkvote

# Or use make
make build
```

### Run with Docker

You can run the entire system including a PostgreSQL database using Docker Compose:

```bash
docker-compose up --build
```

The API will be available at `http://localhost:8080/api`.

## Quick Start

### 1. Create an Election

```bash
# Using SQLite (default)
./zkvote election create \
  --title "Board Election 2024" \
  --candidates "Alice,Bob,Charlie" \
  --duration 24

# Using PostgreSQL
./zkvote election create \
  --db-driver postgres \
  --db-dsn "host=localhost port=5432 user=postgres dbname=zkvote sslmode=disable" \
  --title "Board Election 2024" \
  --candidates "Alice,Bob,Charlie" \
  --duration 24
```

This generates an election ID and authority keys. **Keep the authority key file secure!**

### 2. Register as a Voter

```bash
# Generate voter keys
./zkvote voter keygen --output voter.key

# Register for the election
./zkvote voter register <election-id> --key voter.key
```

Save your Voter ID for casting your vote.

### 3. Cast a Vote

```bash
./zkvote vote cast <election-id> 0 \
  --voter-id <your-voter-id> \
  --key voter.key
```

The candidate index (0, 1, 2...) corresponds to the candidate list.

### 4. Compute Tally

```bash
./zkvote tally compute <election-id> \
  --authority-key data/authority_<election-id>.key
```

### 5. Verify Election

```bash
./zkvote tally verify <election-id>
```

## REST API Usage

### Start the Server

```bash
./zkvote server start --port 8080
```

The API will be available at `http://localhost:8080/api`

### API Endpoints

#### Create Election
```bash
curl -X POST http://localhost:8080/api/elections \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Board Election 2024",
    "description": "Annual board member election",
    "candidates": ["Alice", "Bob", "Charlie"],
    "start_time": "2024-01-01T00:00:00Z",
    "end_time": "2024-01-02T00:00:00Z"
  }'
```

#### Register Voter
```bash
curl -X POST http://localhost:8080/api/elections/<election-id>/register \
  -H "Content-Type: application/json" \
  -d '{
    "public_key": "<voter-public-key>"
  }'
```

#### Cast Vote
```bash
curl -X POST http://localhost:8080/api/elections/<election-id>/vote \
  -H "Content-Type: application/json" \
  -d '{
    "voter_id": "<voter-id>",
    "candidate_index": 0
  }'
```

#### Get Results
```bash
curl http://localhost:8080/api/elections/<election-id>/results
```

#### Verify Election
```bash
curl http://localhost:8080/api/elections/<election-id>/verify
```

## CLI Commands

### Election Management
```bash
zkvote election create --title "..." --candidates "A,B,C"
zkvote election list
zkvote election show <election-id>
```

### Voter Operations
```bash
zkvote voter keygen --output voter.key
zkvote voter register <election-id> --key voter.key
```

### Voting
```bash
zkvote vote cast <election-id> <candidate-index> --voter-id <id> --key voter.key
zkvote vote verify <vote-id>
```

### Tallying
```bash
zkvote tally compute <election-id> --authority-key <key-file>
zkvote tally verify <election-id>
```

### Server
```bash
zkvote server start --port 8080
```

## How It Works

### Cryptographic Protocol

1. **Setup**: Election authority generates public/private key pair and publishes public parameters
2. **Registration**: Voters generate key pairs and register their public keys
3. **Voting**: 
   - Voter encrypts their vote using ElGamal encryption
   - Voter generates a zero-knowledge proof that the vote is valid (0 or 1)
   - Encrypted vote and proof are submitted
4. **Tallying**:
   - All encrypted votes are homomorphically aggregated
   - Authority decrypts the final sum
   - Results are published with verification data
5. **Verification**:
   - Anyone can verify that all votes have valid ZK proofs
   - Anyone can verify the homomorphic aggregation
   - Individual vote privacy is maintained

### Security Properties

- **Ballot Privacy**: Individual votes remain encrypted and anonymous
- **Verifiability**: Anyone can verify election integrity
- **Eligibility**: Only registered voters can vote
- **Uniqueness**: Each voter can vote only once
- **Correctness**: Final tally correctly represents all valid votes

## Project Structure

```
zkvote/
├── cmd/zkvote/              # CLI application
│   ├── main.go
│   └── commands/            # CLI commands
├── internal/
│   ├── crypto/              # Cryptographic primitives
│   ├── models/              # Domain models
│   ├── service/             # Business logic
│   ├── storage/             # Data persistence
│   └── api/                 # REST API handlers
├── web/                     # Web UI (optional)
├── data/                    # Data storage directory
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Custom Identity Providers

The system supports pluggable authentication methods. You can implement custom identity providers for:

- **Biometric authentication** (fingerprint, facial recognition, iris scanning)
- **Hardware security tokens**
- **Multi-factor authentication**
- **Any custom authentication protocol**

See [IDENTITY_PROVIDERS.md](IDENTITY_PROVIDERS.md) for a complete guide on implementing custom authentication methods.

### Example: Fingerprint Authentication

```go
// Create identity from 10 fingerprints
fingerprints := [][]byte{fp1, fp2, ..., fp10}
identity, _ := crypto.NewMultiFingerprintIdentity(fingerprints, metadata)

// Save for later use
im := crypto.NewIdentityManager()
im.SaveIdentity(identity, "voter_fingerprints.id")
```

## Development

### Run Tests
```bash
make test
```

### Build
```bash
make build
```

### Run
```bash
make run
```

### Clean
```bash
make clean
```

## Security Considerations

⚠️ **This implementation is for educational/demonstration purposes.**

For production use, consider:

- Formal security audit
- Threshold cryptography for distributed trust
- Secure key management (HSM)
- Network security (TLS, authentication)
- More robust ZK proof systems (zk-SNARKs with gnark)
- Database backend with proper access controls
- Rate limiting and DDoS protection

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on how to get started.

## License

GNU General Public License v2.0 - see [LICENSE](LICENSE) file for details

## Acknowledgments

- Built with [Gin](https://github.com/gin-gonic/gin) web framework
- CLI powered by [Cobra](https://github.com/spf13/cobra)
- Cryptography using Go's standard `crypto/elliptic` package

## References

- [Zero-Knowledge Proofs](https://en.wikipedia.org/wiki/Zero-knowledge_proof)
- [ElGamal Encryption](https://en.wikipedia.org/wiki/ElGamal_encryption)
- [Pedersen Commitment](https://en.wikipedia.org/wiki/Commitment_scheme#Pedersen_commitment)
- [Schnorr Signature](https://en.wikipedia.org/wiki/Schnorr_signature)
