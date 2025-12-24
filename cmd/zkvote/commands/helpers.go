package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/service"
	"github.com/JoSoft/zkvote/internal/storage"

	// Import database drivers
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

// getStorage initializes storage based on database configuration
func getStorage(dbDriver, dbDSN, dataDir string) (storage.Storage, error) {
	// Set default DSN for SQLite if not provided
	if dbDSN == "" {
		if dbDriver == "sqlite3" || dbDriver == "" {
			// Ensure data directory exists
			if err := os.MkdirAll(dataDir, 0755); err != nil {
				return nil, fmt.Errorf("failed to create data directory: %w", err)
			}
			dbDSN = fmt.Sprintf("file:%s?cache=shared&mode=rwc&_journal_mode=WAL",
				filepath.Join(dataDir, "zkvote.db"))
		} else {
			return nil, fmt.Errorf("database DSN is required for %s", dbDriver)
		}
	}

	// Default to sqlite3 if no driver specified
	if dbDriver == "" {
		dbDriver = "sqlite3"
	}

	store, err := storage.NewSQLStorage(dbDriver, dbDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	return store, nil
}

// initElectionService creates an election service
func initElectionService(store storage.Storage) *service.ElectionService {
	return service.NewElectionService(store)
}

// saveAuthorityKeys saves authority keys to a file
func saveAuthorityKeys(keys *crypto.AuthorityKeys, filename string) error {
	return crypto.SaveAuthorityKeysToFile(keys, filename)
}
