package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

const sessionCookie = "school_session"
const sessionLifetime = 24 * time.Hour

type authSession struct {
	role      string
	studentID int
	expiresAt time.Time
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Class    int    `json:"class"`
	Roll     int    `json:"roll"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid login data")
		return
	}

	session := authSession{expiresAt: time.Now().Add(sessionLifetime)}
	switch {
	case req.Username == loginCredential("ADMIN_USERNAME", "admin") &&
		req.Password == loginCredential("ADMIN_PASSWORD", "12345"):
		session.role = "admin"
	case req.Username == loginCredential("STUDENT_USERNAME", "student") &&
		req.Password == loginCredential("STUDENT_PASSWORD", "09876"):
		if req.Class < 1 || req.Class > 12 || req.Roll < 1 {
			writeError(w, http.StatusBadRequest, "enter a valid class and roll number")
			return
		}
		s.store.mu.Lock()
		for _, student := range s.store.Data.Students {
			if student.Class == req.Class && student.Roll == req.Roll {
				session.role = "student"
				session.studentID = student.ID
				break
			}
		}
		s.store.mu.Unlock()
		if session.role == "" {
			writeError(w, http.StatusUnauthorized, "no student found for that class and roll number")
			return
		}
	default:
		writeError(w, http.StatusUnauthorized, "incorrect username or password")
		return
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		writeError(w, http.StatusInternalServerError, "could not start a secure session")
		return
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	s.authMu.Lock()
	if s.sessions == nil {
		s.sessions = make(map[string]authSession)
	}
	s.sessions[token] = session
	s.authMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(sessionLifetime.Seconds()),
	})
	writeJSON(w, http.StatusOK, map[string]string{"role": session.role})
}

func (s *Server) currentSession(r *http.Request) (authSession, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return authSession{}, false
	}
	s.authMu.Lock()
	defer s.authMu.Unlock()
	session, ok := s.sessions[cookie.Value]
	if !ok {
		return authSession{}, false
	}
	if time.Now().After(session.expiresAt) {
		delete(s.sessions, cookie.Value)
		return authSession{}, false
	}
	return session, true
}

func (s *Server) adminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, ok := s.currentSession(r)
		if !ok || session.role != "admin" {
			writeError(w, http.StatusUnauthorized, "admin login required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) studentOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, ok := s.currentSession(r)
		if !ok || session.role != "student" {
			writeError(w, http.StatusUnauthorized, "student login required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) sessionInfo(w http.ResponseWriter, r *http.Request) {
	session, ok := s.currentSession(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "login required")
		return
	}
	info := map[string]any{"role": session.role}
	if session.role == "student" {
		s.store.mu.Lock()
		defer s.store.mu.Unlock()
		student, found := s.studentByID(session.studentID)
		if !found {
			writeError(w, http.StatusUnauthorized, "student account is no longer available")
			return
		}
		info["student"] = student
	}
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		s.authMu.Lock()
		delete(s.sessions, cookie.Value)
		s.authMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   os.Getenv("COOKIE_SECURE") == "true",
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func loginCredential(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	if os.Getenv("APP_ENV") == "production" {
		return ""
	}
	return fallback
}

func (s *Server) studentPortal(w http.ResponseWriter, r *http.Request) {
	session, ok := s.currentSession(r)
	if !ok || session.role != "student" {
		writeError(w, http.StatusUnauthorized, "student login required")
		return
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	student, found := s.studentByID(session.studentID)
	if !found {
		writeError(w, http.StatusNotFound, "student not found")
		return
	}
	fees := make([]Fee, 0)
	for _, fee := range s.store.Data.Fees {
		if fee.StudentID == student.ID {
			fees = append(fees, fee)
		}
	}
	notices := make([]Notice, 0, len(s.store.Data.Notices))
	for i := len(s.store.Data.Notices) - 1; i >= 0; i-- {
		notices = append(notices, s.store.Data.Notices[i])
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"report":  s.buildReport(student),
		"fees":    fees,
		"notices": notices,
	})
}
