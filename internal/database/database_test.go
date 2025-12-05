package database

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitDatabase(t *testing.T) {
	// Ensure .scratch directory exists
	os.MkdirAll(".scratch", 0755)

	dbPath := ".scratch/test-init.db"
	defer os.Remove(dbPath)

	db, err := Init(dbPath)
	require.NoError(t, err)
	defer db.Close()

	// Verify tables exist
	tables := []string{"users", "sites", "site_config", "refresh_tokens"}
	for _, table := range tables {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 1, count, "Table %s should exist", table)
	}
}
