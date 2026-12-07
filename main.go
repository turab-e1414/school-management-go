package main

import (
	"log"
	"net/http"
)

func main() {
	srv := &Server{store: NewStore("data.json")}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("static")))

	mux.HandleFunc("POST /login", srv.login)
	mux.HandleFunc("POST /logout", srv.logout)
	mux.HandleFunc("GET /session", srv.sessionInfo)
	mux.Handle("GET /student/portal", srv.studentOnly(http.HandlerFunc(srv.studentPortal)))

	mux.Handle("POST /students", srv.adminOnly(http.HandlerFunc(srv.addStudent)))
	mux.Handle("GET /students", srv.adminOnly(http.HandlerFunc(srv.listStudents)))
	mux.Handle("POST /admin/reload", srv.adminOnly(http.HandlerFunc(srv.reloadData)))
	mux.Handle("GET /reports/student", srv.adminOnly(http.HandlerFunc(srv.lookupReport)))
	mux.Handle("GET /students/{id}", srv.adminOnly(http.HandlerFunc(srv.getStudent)))
	mux.Handle("GET /students/{id}/report", srv.adminOnly(http.HandlerFunc(srv.report)))
	mux.Handle("POST /marks", srv.adminOnly(http.HandlerFunc(srv.addMark)))
	mux.Handle("POST /attendance", srv.adminOnly(http.HandlerFunc(srv.markAttendance)))
	mux.Handle("GET /attendance/low", srv.adminOnly(http.HandlerFunc(srv.lowAttendance)))
	mux.Handle("GET /fees", srv.adminOnly(http.HandlerFunc(srv.listFees)))
	mux.Handle("POST /fees", srv.adminOnly(http.HandlerFunc(srv.addFee)))
	mux.Handle("POST /fees/pay", srv.adminOnly(http.HandlerFunc(srv.payFee)))
	mux.Handle("GET /classes/{class}/toppers", srv.adminOnly(http.HandlerFunc(srv.toppers)))
	mux.Handle("POST /notices", srv.adminOnly(http.HandlerFunc(srv.addNotice)))
	mux.Handle("GET /notices", srv.adminOnly(http.HandlerFunc(srv.listNotices)))
	mux.Handle("GET /stats", srv.adminOnly(http.HandlerFunc(srv.stats)))

	log.Println("server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
