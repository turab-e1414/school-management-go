package main

import (
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestAddStudentRejectsClassesOutsideOneToTwelve(t *testing.T) {
	srv := &Server{store: NewStore(filepath.Join(t.TempDir(), "data.json"))}

	for _, class := range []int{0, 13} {
		req := httptest.NewRequest("POST", "/students", strings.NewReader(
			`{"name":"Student","class":`+strconv.Itoa(class)+`,"roll":1}`,
		))
		rec := httptest.NewRecorder()
		srv.addStudent(rec, req)
		if rec.Code != 400 {
			t.Errorf("class %d: expected status 400, got %d", class, rec.Code)
		}
	}
}

func TestListStudentsSortsByClassThenRoll(t *testing.T) {
	srv := &Server{store: NewStore(filepath.Join(t.TempDir(), "data.json"))}
	srv.store.Data.Students = []Student{
		{ID: 1, Name: "Higher Roll", Class: 1, Roll: 3},
		{ID: 2, Name: "Later Class", Class: 12, Roll: 1},
		{ID: 3, Name: "Lower Roll", Class: 1, Roll: 1},
	}

	req := httptest.NewRequest("GET", "/students", nil)
	rec := httptest.NewRecorder()
	srv.listStudents(rec, req)

	body := rec.Body.String()
	first := strings.Index(body, `"id":3`)
	second := strings.Index(body, `"id":1`)
	third := strings.Index(body, `"id":2`)
	if first < 0 || second < 0 || third < 0 || !(first < second && second < third) {
		t.Fatalf("students not sorted by class and roll: %s", body)
	}
}
