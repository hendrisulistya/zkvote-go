# Data Directory

This directory is used for storing local data for the ZK Vote application.

## Directory Contents

- `*.db`: SQLite database files.
- `*.key`: Election authority and participant keys.
- `*.db-shm`, `*.db-wal`: SQLite temporary and WAL files.

## Privacy Note

Files in this directory (databases and keys) are **ignored by Git** to prevent sensitive information or large binary blobs from being committed. Only documentation and example files are tracked.

## Getting Started

1. The application will automatically create the required database files in this directory on first run.
2. If you are using an existing election, place the provided `.key` files here.
