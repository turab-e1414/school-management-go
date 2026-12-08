package main

import (
	"encoding/json"
	"errors"
	"log"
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

func readDatabase(path string) (*Database, []byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var data *Database
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, nil, err
	}
	if data == nil {
		return nil, nil, errors.New("file must contain a JSON object")
	}
	return data, b, nil
}

func initializeDataFile(path, seedPath string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	existing, _, err := readDatabase(path)
	if err == nil && len(existing.Students) > 0 {
		log.Printf("data file ok: %s (%d students)", path, len(existing.Students))
		return nil
	}
	if seedPath != "" {
		seed, b, err := readDatabase(seedPath)
		if err != nil {
			log.Printf("seed load failed (%s): %v", seedPath, err)
			return err
		}
		log.Printf("seeding %s from %s (%d students)", path, seedPath, len(seed.Students))
		return os.WriteFile(path, b, 0600)
	}
	if err == nil {
		return nil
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
	data, _, err := readDatabase(s.path)
	if err != nil {
		log.Printf("load failed (%s): %v", s.path, err)
		s.Data = Database{NextStudentID: 1, NextNoticeID: 1}
		return
	}
	s.Data = *data
	log.Printf("loaded %d students from %s", len(s.Data.Students), s.path)
}

func (s *Store) reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, _, err := readDatabase(s.path)
	if err != nil {
		return err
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