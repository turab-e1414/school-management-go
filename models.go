package main

type Student struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Class    int    `json:"class"`
	Roll     int    `json:"roll"`
	Guardian string `json:"guardian"`
	Phone    string `json:"phone"`
}

type Mark struct {
	StudentID int     `json:"student_id"`
	Subject   string  `json:"subject"`
	Score     float64 `json:"score"`
}

type Attendance struct {
	StudentID int    `json:"student_id"`
	Date      string `json:"date"`
	Present   bool   `json:"present"`
}

type Fee struct {
	StudentID int    `json:"student_id"`
	Month     string `json:"month"`
	Amount    int    `json:"amount"`
	Paid      bool   `json:"paid"`
}

type Notice struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	Date  string `json:"date"`
}

type Database struct {
	Students      []Student    `json:"students"`
	Marks         []Mark       `json:"marks"`
	Attendance    []Attendance `json:"attendance"`
	Fees          []Fee        `json:"fees"`
	Notices       []Notice     `json:"notices"`
	NextStudentID int          `json:"next_student_id"`
	NextNoticeID  int          `json:"next_notice_id"`
}