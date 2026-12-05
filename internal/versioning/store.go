// Package versioning provides SQLite-backed continuous versioning for markdown files.
// All files share a single database (versions.sqlite) stored in the tdx config directory.
package versioning

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/niklas-heer/tdx/internal/config"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// busyTimeout bounds how long Open and each statement wait for other tdx
// processes sharing the database.
const busyTimeout = 5 * time.Second

// VersionInfo holds metadata for a single stored version of a file.
type VersionInfo struct {
	ID        int64
	CreatedAt time.Time
}

// zstdEncoder and zstdDecoder are package-level singletons initialised once.
// Using EncodeAll/DecodeAll for in-memory compression avoids per-call setup overhead.
var (
	zstdEncoder *zstd.Encoder
	zstdDecoder *zstd.Decoder
)

func init() {
	var err error
	zstdEncoder, err = zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedFastest))
	if err != nil {
		panic("versioning: init zstd encoder: " + err.Error())
	}
	zstdDecoder, err = zstd.NewReader(nil, zstd.WithDecoderConcurrency(1))
	if err != nil {
		panic("versioning: init zstd decoder: " + err.Error())
	}
}

// getStoreDir is a variable so it can be overridden in tests.
var getStoreDir = config.GetConfigDir

// originalGetStoreDir stores the original function for reset.
var originalGetStoreDir = config.GetConfigDir

// SetStoreDirForTesting overrides the directory used for the SQLite database in tests.
func SetStoreDirForTesting(dir string) {
	getStoreDir = func() (string, error) {
		return dir, nil
	}
}

// ResetStoreDirForTesting restores the default store directory function.
func ResetStoreDirForTesting() {
	getStoreDir = originalGetStoreDir
}

// DBPath returns the path to the shared versions.sqlite database.
func DBPath() (string, error) {
	storeDir, err := getStoreDir()
	if err != nil {
		return "", fmt.Errorf("versioning: get store dir: %w", err)
	}
	return filepath.Join(storeDir, "versions.sqlite"), nil
}

// Store holds an open shared SQLite database for all markdown files.
type Store struct {
	db          *sql.DB
	dbPath      string
	cacheMu     sync.RWMutex
	fileIDCache map[string]int64 // filePath → files.id cache for this session
	MaxVersions int              // max versions per file (≤0 = unlimited)
}

const initSQL = `
CREATE TABLE IF NOT EXISTS files (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    file_path TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS file_versions (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id        INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
    version_hash   TEXT NOT NULL,
    content        BLOB NOT NULL,
    created_at     DATETIME DEFAULT CURRENT_TIMESTAMP,
    commit_message TEXT,
    UNIQUE(file_id, version_hash)
);

CREATE INDEX IF NOT EXISTS idx_file_versions_file_id ON file_versions(file_id);
`

// Open opens (or creates) the shared version store.
// maxVersions controls the per-file retention limit (≤0 = unlimited).
func Open(maxVersions int) (*Store, error) {
	dbPath, err := DBPath()
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, fmt.Errorf("versioning: create store dir: %w", err)
	}
	// History holds file contents: keep the database owner-only, including
	// files an earlier version created world-readable.
	if err := config.EnsurePrivateFile(dbPath); err != nil {
		return nil, fmt.Errorf("versioning: create database: %w", err)
	}
	config.TightenFile(dbPath + "-wal")
	config.TightenFile(dbPath + "-shm")

	// Immediate transactions take the write lock up front, where the busy
	// timeout applies, instead of failing while upgrading from a read.
	db, err := sql.Open("sqlite", dbPath+"?_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("versioning: open db: %w", err)
	}
	// PRAGMAs are connection-local. Keep one connection per Store so every
	// operation uses the configured durability and contention behavior.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if _, err := db.Exec(fmt.Sprintf("PRAGMA busy_timeout=%d;", busyTimeout.Milliseconds())); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("versioning: set busy timeout: %w", err)
	}

	// Optimise for high-frequency writes.
	if err := execRetryingBusy(db, "PRAGMA journal_mode=WAL;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("versioning: set WAL mode: %w", err)
	}
	if err := execRetryingBusy(db, "PRAGMA synchronous=NORMAL;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("versioning: set synchronous: %w", err)
	}
	if err := execRetryingBusy(db, initSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("versioning: init schema: %w", err)
	}

	return &Store{
		db:          db,
		dbPath:      dbPath,
		fileIDCache: make(map[string]int64),
		MaxVersions: maxVersions,
	}, nil
}

// execRetryingBusy runs idempotent setup statements. Switching a new database
// to WAL can report busy without consulting SQLite's busy handler.
func execRetryingBusy(db *sql.DB, query string) error {
	deadline := time.Now().Add(busyTimeout)
	for delay := time.Millisecond; ; delay = min(2*delay, 50*time.Millisecond) {
		_, err := db.Exec(query)
		if !isBusy(err) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(delay)
	}
}

func isBusy(err error) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	code := sqliteErr.Code() & 0xff // strip extended result codes
	return code == sqlite3.SQLITE_BUSY || code == sqlite3.SQLITE_LOCKED
}

// resolveFileID returns the files.id for filePath, inserting a row if necessary.
// Results are cached for the lifetime of the Store to avoid repeated DB round-trips.
func (s *Store) resolveFileID(filePath string) (int64, error) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if id, ok := s.fileIDCache[filePath]; ok {
		return id, nil
	}
	if _, err := s.db.Exec(`INSERT OR IGNORE INTO files (file_path) VALUES (?)`, filePath); err != nil {
		return 0, fmt.Errorf("versioning: upsert file path: %w", err)
	}
	var id int64
	if err := s.db.QueryRow(`SELECT id FROM files WHERE file_path = ?`, filePath).Scan(&id); err != nil {
		return 0, fmt.Errorf("versioning: resolve file id: %w", err)
	}
	s.fileIDCache[filePath] = id
	return id, nil
}

// SaveVersion records content that tdx committed to filePath, zstd-compressed and
// deduplicated by the SHA-256 of the uncompressed content. Saving the newest
// version again is a no-op. Saving content that matches an older version moves it
// to the newest position, so history and pruning follow what the file holds now.
func (s *Store) SaveVersion(filePath, content string) error {
	return s.saveVersion(filePath, content, true)
}

// RecordRead records content read from filePath only if it is new to the file's
// history. A read can be stale by the time it is recorded, so unlike a save it
// never moves an existing version ahead of newer ones.
func (s *Store) RecordRead(filePath, content string) error {
	return s.saveVersion(filePath, content, false)
}

func (s *Store) saveVersion(filePath, content string, promote bool) (err error) {
	fileID, err := s.resolveFileID(filePath)
	if err != nil {
		return err
	}
	hash := sha256sum(content)
	compressed := zstdEncoder.EncodeAll([]byte(content), nil)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("versioning: save version: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	if promote {
		if _, err = tx.Exec(`
			DELETE FROM file_versions
			WHERE file_id = ? AND version_hash = ?
			  AND id < (SELECT MAX(id) FROM file_versions WHERE file_id = ?)`,
			fileID, hash, fileID,
		); err != nil {
			return fmt.Errorf("versioning: save version: %w", err)
		}
	}
	if _, err = tx.Exec(
		`INSERT OR IGNORE INTO file_versions (file_id, version_hash, content) VALUES (?, ?, ?)`,
		fileID, hash, compressed,
	); err != nil {
		return fmt.Errorf("versioning: save version: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("versioning: save version: %w", err)
	}
	return nil
}

// ReadVersion returns the decompressed content stored in a specific version row for filePath.
// id is the file_versions.id value.
func (s *Store) ReadVersion(filePath string, id int64) (string, error) {
	fileID, err := s.resolveFileID(filePath)
	if err != nil {
		return "", err
	}
	var compressed []byte
	err = s.db.QueryRow(
		`SELECT content FROM file_versions WHERE file_id = ? AND id = ?`,
		fileID, id,
	).Scan(&compressed)
	if err != nil {
		return "", fmt.Errorf("versioning: read version: %w", err)
	}
	decompressed, err := zstdDecoder.DecodeAll(compressed, nil)
	if err != nil {
		return "", fmt.Errorf("versioning: decompress version: %w", err)
	}
	return string(decompressed), nil
}

// Prune removes the oldest versions for filePath, keeping at most maxVersions rows.
// If maxVersions ≤ 0 the call is a no-op.
func (s *Store) Prune(filePath string, maxVersions int) error {
	if maxVersions <= 0 {
		return nil
	}
	fileID, err := s.resolveFileID(filePath)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`
		DELETE FROM file_versions
		WHERE file_id = ?
		  AND id NOT IN (
		    SELECT id FROM file_versions WHERE file_id = ? ORDER BY id DESC LIMIT ?
		  )`, fileID, fileID, maxVersions)
	if err != nil {
		return fmt.Errorf("versioning: prune: %w", err)
	}
	return nil
}

// PruneAll prunes every file path seen this session using maxVersions.
// Intended to be called before Close. It reports every path that could not be pruned.
func (s *Store) PruneAll(maxVersions int) error {
	s.cacheMu.RLock()
	paths := make([]string, 0, len(s.fileIDCache))
	for filePath := range s.fileIDCache {
		paths = append(paths, filePath)
	}
	s.cacheMu.RUnlock()
	var pruneErr error
	for _, filePath := range paths {
		if err := s.Prune(filePath, maxVersions); err != nil {
			pruneErr = errors.Join(pruneErr, fmt.Errorf("%s: %w", filePath, err))
		}
	}
	return pruneErr
}

// ListVersions returns the version history for filePath ordered most-recent-first.
// Returns an empty slice (not an error) if no versions exist for the file.
func (s *Store) ListVersions(filePath string) (versions []VersionInfo, err error) {
	fileID, err := s.resolveFileID(filePath)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(
		`SELECT id, created_at FROM file_versions WHERE file_id = ? ORDER BY id DESC`,
		fileID,
	)
	if err != nil {
		return nil, fmt.Errorf("versioning: list versions: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("versioning: close version rows: %w", closeErr)
		}
	}()
	for rows.Next() {
		var v VersionInfo
		var createdAt string
		if err := rows.Scan(&v.ID, &createdAt); err != nil {
			return nil, fmt.Errorf("versioning: list versions scan: %w", err)
		}
		// modernc.org/sqlite returns CURRENT_TIMESTAMP as RFC3339 ("2006-01-02T15:04:05Z").
		// Try that first, then the classic SQLite space-separated format as a fallback.
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
			if t, err := time.Parse(layout, createdAt); err == nil {
				v.CreatedAt = t
				break
			}
		}
		versions = append(versions, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("versioning: list versions rows: %w", err)
	}
	if versions == nil {
		versions = []VersionInfo{}
	}
	return versions, err
}

// Close copies what it can of the WAL into the main database file, then closes
// the connection. Writes are durable once committed, so a checkpoint that
// another process keeps busy is not a failure: its frames stay in the WAL for a
// later checkpoint, and SQLite removes the WAL when the last connection closes.
func (s *Store) Close() error {
	// PASSIVE never waits for or blocks other readers and writers.
	_, checkpointErr := s.db.Exec("PRAGMA wal_checkpoint(PASSIVE)")
	if isBusy(checkpointErr) {
		checkpointErr = nil
	}
	closeErr := s.db.Close()
	if checkpointErr != nil {
		checkpointErr = fmt.Errorf("versioning: checkpoint WAL: %w", checkpointErr)
	}
	if closeErr != nil {
		closeErr = fmt.Errorf("versioning: close database: %w", closeErr)
	}
	return errors.Join(checkpointErr, closeErr)
}

func sha256sum(str string) string {
	h := sha256.Sum256([]byte(str))
	return hex.EncodeToString(h[:])
}
