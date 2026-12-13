package database

import (
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

// DatabaseName is the database file's name; LegacyDatabaseName was its
// name before 1.10.0, from the app's first name.
const (
	DatabaseName       = "orlanumis.db"
	LegacyDatabaseName = "ancientcoins.db"
)

// MoveLegacyDatabase gives the database of an older version its new name:
// when dbPath is an orlanumis.db that does not exist yet and an
// ancientcoins.db is in the same folder, that file and its -wal and -shm
// files are renamed. It must run before anything opens the database. A
// dbPath with another name (set by hand) is left alone, and so are both
// files when both are there.
//
// The -wal and -shm files go first and the database last: stopped half way,
// the next start finds the old database still there and finishes, and the
// database never meets a write-ahead log that is not its own.
func MoveLegacyDatabase(dbPath string) error {
	if filepath.Base(dbPath) != DatabaseName {
		return nil
	}
	legacy := filepath.Join(filepath.Dir(dbPath), LegacyDatabaseName)
	if _, err := os.Stat(dbPath); err == nil {
		if _, err := os.Stat(legacy); err == nil {
			log.Printf("[WARN] [database] Both %s and %s are there: %s is used and %s is left as it is", dbPath, legacy, dbPath, legacy)
		}
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if _, err := os.Stat(legacy); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.Rename(legacy+suffix, dbPath+suffix); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := os.Rename(legacy, dbPath); err != nil {
		return err
	}
	log.Printf("[INFO] [database] The database %s is now %s", legacy, dbPath)
	return nil
}
