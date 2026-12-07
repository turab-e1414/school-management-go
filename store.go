package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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

func initializeDataFile(path, seedPath string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	if seedPath != "" {
		b, err := os.ReadFile(seedPath)
		if err != nil {
			return err
		}
		var data *Database
		if err := json.Unmarshal(b, &data); err != nil {
			return err
		}
		if data == nil {
			return errors.New("seed data file must contain a JSON object")
		}
		return os.WriteFile(path, b, 0600)
	}
	data := Database{
		Students:      []Student{},
		Marks:         []Mark{},
		Attendance:    []Attendance{},
		Fees:          []Fee{},
		Notices:       []Notice{},
		NextStudentID: 1,
		NextNoticeID:  1,
	}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

func (s *Store) load() {
	b, err := os.ReadFile(s.path)
	if err != nil {
		s.Data = Database{NextStudentID: 1, NextNoticeID: 1}
		return
	}
	json.Unmarshal(b, &s.Data)
}

func (s *Store) reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	b, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var data *Database
	if err := json.Unmarshal(b, &data); err != nil {
		return err
	}
	if data == nil {
		return errors.New("data file must contain a JSON object")
	}
	s.Data = *data
	return nil
}

func (s *Store) save() error {
	b, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0644)
}
