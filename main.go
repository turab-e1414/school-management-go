package main

import (
	"log"
	"net/http"
)

const adminKey = "school-secret"

func adminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Header.Get("X-Admin-Key") != adminKey {
			writeError(w, 401, "admin key required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	srv := &Server{store: NewStore("data.json")}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("static")))

	mux.HandleFunc("POST /students", srv.addStudent)
	mux.HandleFunc("GET /students", srv.listStudents)
	mux.HandleFunc("POST /admin/reload", srv.reloadData)
	mux.HandleFunc("GET /reports/student", srv.lookupReport)
	mux.HandleFunc("GET /students/{id}", srv.getStudent)
	mux.HandleFunc("GET /students/{id}/report", srv.report)
	mux.HandleFunc("POST /marks", srv.addMark)
	mux.HandleFunc("POST /attendance", srv.markAttendance)
	mux.HandleFunc("GET /attendance/low", srv.lowAttendance)
	mux.HandleFunc("GET /fees", srv.listFees)
	mux.HandleFunc("POST /fees", srv.addFee)
	mux.HandleFunc("POST /fees/pay", srv.payFee)
	mux.HandleFunc("GET /classes/{class}/toppers", srv.toppers)
	mux.HandleFunc("POST /notices", srv.addNotice)
	mux.HandleFunc("GET /notices", srv.listNotices)
	mux.HandleFunc("GET /stats", srv.stats)

	log.Println("server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", adminOnly(mux)))
}
