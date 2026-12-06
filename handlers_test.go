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

func TestLookupReportByIDOrClassAndRoll(t *testing.T) {
	srv := &Server{store: NewStore(filepath.Join(t.TempDir(), "data.json"))}
	srv.store.Data.Students = []Student{
		{ID: 1, Name: "Class Six Student", Class: 6, Roll: 2},
		{ID: 2, Name: "Class Ten Student", Class: 10, Roll: 2},
	}

	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantID     int
	}{
		{name: "by student ID", query: "student_id=1", wantStatus: 200, wantID: 1},
		{name: "by class and roll", query: "roll=2&class=10", wantStatus: 200, wantID: 2},
		{name: "ID and roll must match", query: "student_id=1&roll=2&class=10", wantStatus: 404},
		{name: "roll requires class", query: "roll=2", wantStatus: 400},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/reports/student?"+test.query, nil)
			rec := httptest.NewRecorder()
			srv.lookupReport(rec, req)
			if rec.Code != test.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", test.wantStatus, rec.Code, rec.Body.String())
			}
			if test.wantStatus != 200 {
				return
			}
			var report Report
			if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
				t.Fatalf("decode report: %v", err)
			}
			if report.Student.ID != test.wantID {
				t.Fatalf("expected report for student %d, got %d", test.wantID, report.Student.ID)
			}
		})
	}
}

func TestListFeesShowsStudentAndPaymentStatus(t *testing.T) {
	srv := &Server{store: NewStore(filepath.Join(t.TempDir(), "data.json"))}
	srv.store.Data.Students = []Student{{ID: 1, Name: "Student", Class: 4, Roll: 2}}
	srv.store.Data.Fees = []Fee{
		{StudentID: 1, Month: "December", Amount: 1000, Paid: true},
		{StudentID: 1, Month: "January", Amount: 1000, Paid: false},
	}

	req := httptest.NewRequest("GET", "/fees", nil)
	rec := httptest.NewRecorder()
	srv.listFees(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var rows []struct {
		StudentName string `json:"student_name"`
		Month       string `json:"month"`
		Paid        bool   `json:"paid"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode fee list: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("unexpected fee list: %+v", rows)
	}
	paidByMonth := make(map[string]bool, len(rows))
	for _, row := range rows {
		if row.StudentName != "Student" {
			t.Fatalf("fee row is missing student name: %+v", row)
		}
		paidByMonth[row.Month] = row.Paid
	}
	if paidByMonth["December"] != true || paidByMonth["January"] != false {
		t.Fatalf("unexpected fee payment statuses: %+v", paidByMonth)
	}
}

func TestStatsIncludesPaidFeeTotal(t *testing.T) {
	srv := &Server{store: NewStore(filepath.Join(t.TempDir(), "data.json"))}
	srv.store.Data.Students = []Student{{ID: 1, Name: "Student", Class: 1, Roll: 1}}
	srv.store.Data.Fees = []Fee{
		{StudentID: 1, Month: "December", Amount: 1000, Paid: true},
		{StudentID: 1, Month: "January", Amount: 500, Paid: false},
	}

	req := httptest.NewRequest("GET", "/stats", nil)
	rec := httptest.NewRecorder()
	srv.stats(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var stats map[string]int
	if err := json.Unmarshal(rec.Body.Bytes(), &stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats["paid_fees"] != 1000 || stats["due_fees"] != 500 {
		t.Fatalf("unexpected fee totals: %+v", stats)
	}
}
