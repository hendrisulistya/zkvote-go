# Contributing to ZK Vote

Thank you for your interest in contributing to ZK Vote! This document provides guidelines for contributing to this project.

## How to Contribute

### 1. Fork and Clone
Fork the repository on GitHub and clone your fork locally:
```bash
git clone https://github.com/YOUR_USERNAME/zkvote.git
cd zkvote
```

### 2. Create a Branch
Create a descriptive branch for your changes:
```bash
git checkout -b feature/your-feature-name
# or
git checkout -b fix/your-bug-fix
```

### 3. Development Environment
- Ensure you have **Go 1.21+** installed.
- Install dependencies: `go mod download`
- Run the code: `make run`

### 4. Coding Standards
- Follow standard Go formatting: `make fmt`
- Run linting: `make lint`
- Write clear, concise commit messages.
- Ensure all new features are covered by tests.

### 5. Running Tests
Run all tests to ensure no regressions:
```bash
make test
```

### 6. Submit a Pull Request
Push your branch to your fork and submit a Pull Request against the `main` branch of the original repository.

## Project Structure
- `cmd/zkvote`: CLI entry point and commands.
- `internal/crypto`: Core cryptographic logic (ElGamal, ZK Proofs).
- `internal/api`: REST API implementation.
- `internal/service`: Business logic for elections and voting.
- `internal/storage`: Database persistence layer.

## Reporting Issues
If you find a bug or have a feature request, please open an issue on the GitHub repository.

## License
By contributing, you agree that your contributions will be licensed under the GNU General Public License v2.0.
