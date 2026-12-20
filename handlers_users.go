package main

import (
    "log"
    "net/http"
    "strings"

    "golang.org/x/crypto/bcrypt"
)

type UserRow struct {
    ID       int
    Username string
    Role     string
}

type UsersPage struct {
    Users   []UserRow
    Message string
    Success bool
    User    Session
}

// requireAdmin wraps a protected handler and allows only admins.
func requireAdmin(next protectedHandler) protectedHandler {
    return func(w http.ResponseWriter, r *http.Request, s Session) {
        if !s.IsAdmin() {
            http.Error(w, "Forbidden: admin only", http.StatusForbidden)
            return
        }
        next(w, r, s)
    }
}

func usersHandler(w http.ResponseWriter, r *http.Request, s Session) {
    page := UsersPage{User: s}

    if r.Method == http.MethodPost {
        username := strings.TrimSpace(r.FormValue("username"))
        password := r.FormValue("password")
        role := r.FormValue("role")

        if username == "" || password == "" {
            page.Message = "Username and password are required."
            page.Success = false
        } else if role != "admin" && role != "staff" {
            page.Message = "Invalid role."
            page.Success = false
        } else {
            hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
            if err != nil {
                log.Println(err)
                page.Message = "Could not create the user."
                page.Success = false
            } else {
                _, err = db.Exec(
                    "INSERT INTO users (username, password, role) VALUES (?, ?, ?)",
                    username, string(hash), role)
                if err == nil {
                    page.Message = "User created successfully."
                    page.Success = true
                } else if mysqlErrNo(err) == 1062 {
                    page.Message = "That username is already taken."
                    page.Success = false
                } else {
                    log.Println(err)
                    page.Message = "Could not create the user."
                    page.Success = false
                }
            }
        }
    }

    rows, err := db.Query("SELECT id, username, role FROM users ORDER BY id")
    if err != nil {
        log.Println(err)
        http.Error(w, "Server error", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    for rows.Next() {
        var u UserRow
        if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
            log.Println(err)
            http.Error(w, "Server error", http.StatusInternalServerError)
            return
        }
        page.Users = append(page.Users, u)
    }

    tpl.ExecuteTemplate(w, "users.html", page)
}