package main

import (
	"encoding/json"
	"os"
	"sync"
)

type Store struct {
	mu   sync.Mutex
	path string
	Data Database
}

func NewStore(path string) *Store {
	s := &Store{path: path}
	s.load()
	return s
}

func (s *Store) load() {
	b, err := os.ReadFile(s.path)
	if err != nil {
		s.Data = Database{NextStudentID: 1, NextNoticeID: 1}
		return
	}
	json.Unmarshal(b, &s.Data)
}

func (s *Store) save() error {
	b, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0644)
}