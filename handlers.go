package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"
)

type Server struct {
	store    *Store
	authMu   sync.Mutex
	sessions map[string]authSession
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) studentByID(id int) (Student, bool) {
	for _, st := range s.store.Data.Students {
		if st.ID == id {
			return st, true
		}
	}
	return Student{}, false
}

func (s *Server) marksOf(id int) []Mark {
	var out []Mark
	for _, m := range s.store.Data.Marks {
		if m.StudentID == id {
			out = append(out, m)
		}
	}
	return out
}

func (s *Server) attendancePercent(id int) (float64, bool) {
	total, present := 0, 0
	for _, a := range s.store.Data.Attendance {
		if a.StudentID == id {
			total++
			if a.Present {
				present++
			}
		}
	}
	if total == 0 {
		return 0, false
	}
	return float64(present) * 100 / float64(total), true
}

func (s *Server) dueFees(id int) int {
	due := 0
	for _, f := range s.store.Data.Fees {
		if f.StudentID == id && !f.Paid {
			due += f.Amount
		}
	}
	return due
}

func (s *Server) reloadData(w http.ResponseWriter, r *http.Request) {
	if err := s.store.reload(); err != nil {
		log.Printf("reload data file %q: %v", s.store.path, err)
		writeError(w, http.StatusInternalServerError, "could not reload data.json; check that it contains valid JSON")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "data.json reloaded"})
}

func (s *Server) addStudent(w http.ResponseWriter, r *http.Request) {
	var st Student
	if err := json.NewDecoder(r.Body).Decode(&st); err != nil || st.Name == "" || st.Class < 1 || st.Class > 12 || st.Roll < 1 {
		writeError(w, 400, "invalid student data")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for _, x := range s.store.Data.Students {
		if x.Class == st.Class && x.Roll == st.Roll {
			writeError(w, 409, "roll already taken in this class")
			return
		}
	}
	st.ID = s.store.Data.NextStudentID
	s.store.Data.NextStudentID++
	s.store.Data.Students = append(s.store.Data.Students, st)
	s.store.save()
	writeJSON(w, 201, st)
}

func (s *Server) listStudents(w http.ResponseWriter, r *http.Request) {
	class := 0
	if value := r.URL.Query().Get("class"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 12 {
			writeError(w, http.StatusBadRequest, "class must be between 1 and 12")
			return
		}
		class = parsed
	}

	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	out := []Student{}
	for _, st := range s.store.Data.Students {
		if class == 0 || st.Class == class {
			out = append(out, st)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Class != out[j].Class {
			return out[i].Class < out[j].Class
		}
		if out[i].Roll != out[j].Roll {
			return out[i].Roll < out[j].Roll
		}
		return out[i].Name < out[j].Name
	})
	writeJSON(w, 200, out)
}

func (s *Server) getStudent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "bad id")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	st, ok := s.studentByID(id)
	if !ok {
		writeError(w, 404, "student not found")
		return
	}
	writeJSON(w, 200, st)
}

func (s *Server) addMark(w http.ResponseWriter, r *http.Request) {
	var m Mark
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil || m.Subject == "" || m.Score < 0 || m.Score > 100 {
		writeError(w, 400, "invalid mark data")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	if _, ok := s.studentByID(m.StudentID); !ok {
		writeError(w, 404, "student not found")
		return
	}
	for i, old := range s.store.Data.Marks {
		if old.StudentID == m.StudentID && old.Subject == m.Subject {
			s.store.Data.Marks[i].Score = m.Score
			s.store.save()
			writeJSON(w, 200, m)
			return
		}
	}
	s.store.Data.Marks = append(s.store.Data.Marks, m)
	s.store.save()
	writeJSON(w, 201, m)
}

func (s *Server) markAttendance(w http.ResponseWriter, r *http.Request) {
	var a Attendance
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		writeError(w, 400, "invalid attendance data")
		return
	}
	if _, err := time.Parse("2006-01-02", a.Date); err != nil {
		writeError(w, 400, "date must be YYYY-MM-DD")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	if _, ok := s.studentByID(a.StudentID); !ok {
		writeError(w, 404, "student not found")
		return
	}
	for i, old := range s.store.Data.Attendance {
		if old.StudentID == a.StudentID && old.Date == a.Date {
			s.store.Data.Attendance[i].Present = a.Present
			s.store.save()
			writeJSON(w, 200, a)
			return
		}
	}
	s.store.Data.Attendance = append(s.store.Data.Attendance, a)
	s.store.save()
	writeJSON(w, 201, a)
}

func (s *Server) addFee(w http.ResponseWriter, r *http.Request) {
	var f Fee
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil || f.Month == "" || f.Amount <= 0 {
		writeError(w, 400, "invalid fee data")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	if _, ok := s.studentByID(f.StudentID); !ok {
		writeError(w, 404, "student not found")
		return
	}
	f.Paid = false
	s.store.Data.Fees = append(s.store.Data.Fees, f)
	s.store.save()
	writeJSON(w, 201, f)
}

func (s *Server) listFees(w http.ResponseWriter, r *http.Request) {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()

	type feeRow struct {
		StudentID   int    `json:"student_id"`
		StudentName string `json:"student_name"`
		Class       int    `json:"class"`
		Roll        int    `json:"roll"`
		Month       string `json:"month"`
		Amount      int    `json:"amount"`
		Paid        bool   `json:"paid"`
	}

	students := make(map[int]Student, len(s.store.Data.Students))
	for _, student := range s.store.Data.Students {
		students[student.ID] = student
	}

	out := make([]feeRow, 0, len(s.store.Data.Fees))
	for _, fee := range s.store.Data.Fees {
		student, ok := students[fee.StudentID]
		if !ok {
			log.Printf("fee record references unknown student id %d", fee.StudentID)
			writeError(w, http.StatusInternalServerError, "fee record references an unknown student")
			return
		}
		out = append(out, feeRow{
			StudentID:   student.ID,
			StudentName: student.Name,
			Class:       student.Class,
			Roll:        student.Roll,
			Month:       fee.Month,
			Amount:      fee.Amount,
			Paid:        fee.Paid,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Class != out[j].Class {
			return out[i].Class < out[j].Class
		}
		if out[i].Roll != out[j].Roll {
			return out[i].Roll < out[j].Roll
		}
		return out[i].Month < out[j].Month
	})
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) payFee(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StudentID int    `json:"student_id"`
		Month     string `json:"month"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid data")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for i, f := range s.store.Data.Fees {
		if f.StudentID == req.StudentID && f.Month == req.Month {
			s.store.Data.Fees[i].Paid = true
			s.store.save()
			writeJSON(w, 200, s.store.Data.Fees[i])
			return
		}
	}
	writeError(w, 404, "fee record not found")
}

type ReportLine struct {
	Subject string  `json:"subject"`
	Score   float64 `json:"score"`
	Grade   string  `json:"grade"`
	Point   float64 `json:"point"`
}

type Report struct {
	Student           Student      `json:"student"`
	Lines             []ReportLine `json:"lines"`
	GPA               float64      `json:"gpa"`
	AttendancePercent float64      `json:"attendance_percent"`
	Attendance        []Attendance `json:"attendance"`
	DueFees           int          `json:"due_fees"`
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "bad id")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	st, ok := s.studentByID(id)
	if !ok {
		writeError(w, 404, "student not found")
		return
	}
	writeJSON(w, 200, s.buildReport(st))
}

func (s *Server) lookupReport(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	studentID, err := parseOptionalPositiveInt(query.Get("student_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "student_id must be a positive number")
		return
	}
	roll, err := parseOptionalPositiveInt(query.Get("roll"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "roll must be a positive number")
		return
	}
	class, err := parseOptionalPositiveInt(query.Get("class"))
	if err != nil || class > 12 {
		writeError(w, http.StatusBadRequest, "class must be between 1 and 12")
		return
	}
	if studentID == 0 && (roll == 0 || class == 0) || (roll == 0) != (class == 0) {
		writeError(w, http.StatusBadRequest, "provide a student ID or both roll number and class")
		return
	}

	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for _, st := range s.store.Data.Students {
		if studentID != 0 && st.ID != studentID {
			continue
		}
		if roll != 0 && (st.Roll != roll || st.Class != class) {
			continue
		}
		writeJSON(w, http.StatusOK, s.buildReport(st))
		return
	}
	writeError(w, http.StatusNotFound, "student not found; check the ID, roll, and class")
}

func parseOptionalPositiveInt(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		return 0, strconv.ErrSyntax
	}
	return n, nil
}

func (s *Server) buildReport(st Student) Report {
	id := st.ID
	marks := s.marksOf(id)
	rep := Report{Student: st, Lines: []ReportLine{}, Attendance: []Attendance{}}
	for _, m := range marks {
		g, p := gradeFor(m.Score)
		rep.Lines = append(rep.Lines, ReportLine{m.Subject, m.Score, g, p})
	}
	for _, attendance := range s.store.Data.Attendance {
		if attendance.StudentID == id {
			rep.Attendance = append(rep.Attendance, attendance)
		}
	}
	sort.Slice(rep.Attendance, func(i, j int) bool {
		return rep.Attendance[i].Date < rep.Attendance[j].Date
	})
	rep.GPA = gpaFor(marks)
	rep.AttendancePercent, _ = s.attendancePercent(id)
	rep.DueFees = s.dueFees(id)
	return rep
}

func (s *Server) lowAttendance(w http.ResponseWriter, r *http.Request) {
	below, err := strconv.ParseFloat(r.URL.Query().Get("below"), 64)
	if err != nil {
		below = 75
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	type row struct {
		Name    string  `json:"name"`
		Class   int     `json:"class"`
		Roll    int     `json:"roll"`
		Percent float64 `json:"percent"`
	}
	out := []row{}
	for _, st := range s.store.Data.Students {
		p, has := s.attendancePercent(st.ID)
		if has && p < below {
			out = append(out, row{st.Name, st.Class, st.Roll, p})
		}
	}
	writeJSON(w, 200, out)
}

func (s *Server) toppers(w http.ResponseWriter, r *http.Request) {
	class, err := strconv.Atoi(r.PathValue("class"))
	if err != nil {
		writeError(w, 400, "bad class")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	type row struct {
		Name  string  `json:"name"`
		Roll  int     `json:"roll"`
		GPA   float64 `json:"gpa"`
		Total float64 `json:"total"`
	}
	out := []row{}
	for _, st := range s.store.Data.Students {
		if st.Class != class {
			continue
		}
		marks := s.marksOf(st.ID)
		if len(marks) == 0 {
			continue
		}
		total := 0.0
		for _, m := range marks {
			total += m.Score
		}
		out = append(out, row{st.Name, st.Roll, gpaFor(marks), total})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].GPA != out[j].GPA {
			return out[i].GPA > out[j].GPA
		}
		return out[i].Total > out[j].Total
	})
	if len(out) > 3 {
		out = out[:3]
	}
	writeJSON(w, 200, out)
}

func (s *Server) addNotice(w http.ResponseWriter, r *http.Request) {
	var n Notice
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil || n.Title == "" {
		writeError(w, 400, "invalid notice")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	n.ID = s.store.Data.NextNoticeID
	s.store.Data.NextNoticeID++
	n.Date = time.Now().Format("2006-01-02")
	s.store.Data.Notices = append(s.store.Data.Notices, n)
	s.store.save()
	writeJSON(w, 201, n)
}

func (s *Server) listNotices(w http.ResponseWriter, r *http.Request) {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	list := s.store.Data.Notices
	out := make([]Notice, 0, len(list))
	for i := len(list) - 1; i >= 0; i-- {
		out = append(out, list[i])
	}
	writeJSON(w, 200, out)
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	due, paid, low := 0, 0, 0
	for _, st := range s.store.Data.Students {
		due += s.dueFees(st.ID)
		if p, has := s.attendancePercent(st.ID); has && p < 75 {
			low++
		}
	}
	for _, fee := range s.store.Data.Fees {
		if fee.Paid {
			paid += fee.Amount
		}
	}
	writeJSON(w, 200, map[string]int{
		"students":       len(s.store.Data.Students),
		"low_attendance": low,
		"due_fees":       due,
		"paid_fees":      paid,
		"notices":        len(s.store.Data.Notices),
	})
}
