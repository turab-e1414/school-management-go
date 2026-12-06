package main

import (
	"encoding/json"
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

func TestStudentReportIncludesSortedAttendanceDates(t *testing.T) {
	srv := &Server{store: NewStore(filepath.Join(t.TempDir(), "data.json"))}
	srv.store.Data.Students = []Student{{ID: 1, Name: "Student", Class: 1, Roll: 1}}
	srv.store.Data.Attendance = []Attendance{
		{StudentID: 1, Date: "2026-12-03", Present: false},
		{StudentID: 1, Date: "2026-11-28", Present: true},
	}

	req := httptest.NewRequest("GET", "/students/1/report", nil)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()
	srv.report(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var report Report
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if len(report.Attendance) != 2 {
		t.Fatalf("expected 2 attendance records, got %d", len(report.Attendance))
	}
	if report.Attendance[0].Date != "2026-11-28" || report.Attendance[1].Date != "2026-12-03" {
		t.Fatalf("attendance dates are not sorted: %+v", report.Attendance)
	}
}
