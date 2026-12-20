package main

import (
    "crypto/rand"
    "encoding/hex"
    "net/http"
    "sync"
)

type Session struct {
    UserID   int
    Username string
    Role     string
}

func (s Session) IsAdmin() bool { return s.Role == "admin" }

const cookieName = "session_id"

var (
    sessions   = map[string]Session{} // token -> session data
    sessionsMu sync.RWMutex
)

func newToken() string {
    b := make([]byte, 32)
    rand.Read(b)
    return hex.EncodeToString(b)
}

func startSession(w http.ResponseWriter, s Session) {
    token := newToken()
    sessionsMu.Lock()
    sessions[token] = s
    sessionsMu.Unlock()

    http.SetCookie(w, &http.Cookie{
        Name:     cookieName,
        Value:    token,
        Path:     "/",
        HttpOnly: true,
        SameSite: http.SameSiteLaxMode,
    })
}

func currentSession(r *http.Request) (Session, bool) {
    c, err := r.Cookie(cookieName)
    if err != nil {
        return Session{}, false
    }
    sessionsMu.RLock()
    defer sessionsMu.RUnlock()
    s, ok := sessions[c.Value]
    return s, ok
}

func endSession(w http.ResponseWriter, r *http.Request) {
    if c, err := r.Cookie(cookieName); err == nil {
        sessionsMu.Lock()
        delete(sessions, c.Value)
        sessionsMu.Unlock()
    }
    http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
}

type protectedHandler func(w http.ResponseWriter, r *http.Request, s Session)

func requireLogin(next protectedHandler) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        s, ok := currentSession(r)
        if !ok {
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }
        next(w, r, s)
    }
}