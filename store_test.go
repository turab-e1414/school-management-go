package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreReloadLoadsUpdatedData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	store := NewStore(path)
	updatedData := `{"students":[{"id":7,"name":"Reloaded","class":2,"roll":1}],"next_student_id":8}`
	if err := os.WriteFile(path, []byte(updatedData), 0600); err != nil {
		t.Fatal(err)
	}

	if err := store.reload(); err != nil {
		t.Fatalf("reload returned an error: %v", err)
	}
	if len(store.Data.Students) != 1 || store.Data.Students[0].ID != 7 {
		t.Fatalf("reload did not replace store data: %+v", store.Data.Students)
	}
}

func TestStoreReloadKeepsCurrentDataOnInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	store := NewStore(path)
	store.Data.Students = []Student{{ID: 1, Name: "Existing", Class: 1, Roll: 1}}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := store.reload(); err == nil {
		t.Fatal("expected invalid JSON to fail reload")
	}
	if len(store.Data.Students) != 1 || store.Data.Students[0].ID != 1 {
		t.Fatalf("invalid reload changed current data: %+v", store.Data.Students)
	}
}

func TestInitializeDataFileCreatesEmptyDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "persistent", "data.json")
	if err := initializeDataFile(path, ""); err != nil {
		t.Fatalf("initialize data file: %v", err)
	}

	store := NewStore(path)
	if len(store.Data.Students) != 0 || store.Data.NextStudentID != 1 || store.Data.NextNoticeID != 1 {
		t.Fatalf("unexpected initial database: %+v", store.Data)
	}
}

func TestInitializeDataFilePreservesExistingData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	existing := []byte(`{"students":[{"id":7,"name":"Existing","class":2,"roll":1}],"next_student_id":8}`)
	if err := os.WriteFile(path, existing, 0600); err != nil {
		t.Fatal(err)
	}

	if err := initializeDataFile(path, ""); err != nil {
		t.Fatalf("initialize existing data file: %v", err)
	}
	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != string(existing) {
		t.Fatalf("existing data was changed: %s", actual)
	}
}

func TestInitializeDataFileSeedsDatabaseOnlyWhenMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "persistent", "data.json")
	seedPath := filepath.Join(dir, "seed.json")
	seed := `{"students":[{"id":7,"name":"Demo","class":2,"roll":1}],"next_student_id":8,"next_notice_id":1}`
	if err := os.WriteFile(seedPath, []byte(seed), 0600); err != nil {
		t.Fatal(err)
	}

	if err := initializeDataFile(path, seedPath); err != nil {
		t.Fatalf("initialize from seed data: %v", err)
	}
	store := NewStore(path)
	if len(store.Data.Students) != 1 || store.Data.Students[0].Name != "Demo" {
		t.Fatalf("seed data was not loaded: %+v", store.Data.Students)
	}

	if err := os.WriteFile(path, []byte(`{"students":[],"next_student_id":1,"next_notice_id":1}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := initializeDataFile(path, seedPath); err != nil {
		t.Fatalf("initialize existing database: %v", err)
	}
	store = NewStore(path)
	if len(store.Data.Students) != 0 {
		t.Fatalf("existing database was overwritten by seed data: %+v", store.Data.Students)
	}
}
