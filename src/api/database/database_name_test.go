package database

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o640); err != nil {
			t.Fatal(err)
		}
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		return "(missing)"
	}
	return string(data)
}

// An older version's database, with its write-ahead log, takes the new name.
func TestMoveLegacyDatabase_RenamesTheDatabaseAndItsLog(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"ancientcoins.db": "db", "ancientcoins.db-wal": "wal", "ancientcoins.db-shm": "shm"})
	dbPath := filepath.Join(dir, "orlanumis.db")

	if err := MoveLegacyDatabase(dbPath); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"orlanumis.db": "db", "orlanumis.db-wal": "wal", "orlanumis.db-shm": "shm",
		"ancientcoins.db": "(missing)", "ancientcoins.db-wal": "(missing)",
	} {
		if got := readFile(t, filepath.Join(dir, name)); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	// Again: nothing left to do.
	if err := MoveLegacyDatabase(dbPath); err != nil {
		t.Fatal(err)
	}
}

// Stopped after the log moved, the next start moves the database too.
func TestMoveLegacyDatabase_FinishesAMoveStoppedHalfWay(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"ancientcoins.db": "db", "orlanumis.db-wal": "wal"})
	dbPath := filepath.Join(dir, "orlanumis.db")

	if err := MoveLegacyDatabase(dbPath); err != nil {
		t.Fatal(err)
	}
	if readFile(t, dbPath) != "db" || readFile(t, dbPath+"-wal") != "wal" {
		t.Fatalf("database %q, log %q", readFile(t, dbPath), readFile(t, dbPath+"-wal"))
	}
}

// Both there, another name set by hand, or a new install: nothing moves.
func TestMoveLegacyDatabase_LeavesOtherCasesAlone(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"ancientcoins.db": "old", "orlanumis.db": "new"})
	if err := MoveLegacyDatabase(filepath.Join(dir, "orlanumis.db")); err != nil {
		t.Fatal(err)
	}
	if readFile(t, filepath.Join(dir, "ancientcoins.db")) != "old" || readFile(t, filepath.Join(dir, "orlanumis.db")) != "new" {
		t.Fatal("both files must stay as they are")
	}

	byHand := t.TempDir()
	writeFiles(t, byHand, map[string]string{"ancientcoins.db": "old"})
	if err := MoveLegacyDatabase(filepath.Join(byHand, "coins.db")); err != nil {
		t.Fatal(err)
	}
	if readFile(t, filepath.Join(byHand, "ancientcoins.db")) != "old" {
		t.Fatal("a database named by hand is not looked for")
	}

	fresh := t.TempDir()
	if err := MoveLegacyDatabase(filepath.Join(fresh, "orlanumis.db")); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(fresh); len(entries) != 0 {
		t.Fatalf("a new install got %d files", len(entries))
	}
}
