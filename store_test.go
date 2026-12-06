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
