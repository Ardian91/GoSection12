package main

import (
    "html/template"
    "log"
    "net/http"
)

var tpl = template.Must(
    template.New("").Funcs(template.FuncMap{
        "inc": func(i int) int { return i + 1 },
    }).ParseGlob("templates/*.html"))

func main() {
    connectDB()
    defer db.Close()

    mux := http.NewServeMux()

    // ---------- Public routes (no login required) ----------
    mux.HandleFunc("/login", loginHandler)
    mux.HandleFunc("/logout", logoutHandler)

    // ---------- Protected routes (any logged-in user) ----------
    mux.HandleFunc("GET /{$}", requireLogin(indexHandler))
    mux.HandleFunc("/create", requireLogin(createHandler))
    mux.HandleFunc("/edit", requireLogin(editHandler))
    mux.HandleFunc("/delete", requireLogin(requireAdmin(deleteHandler)))

    // ---------- Admin-only route ----------
    mux.HandleFunc("/users", requireLogin(requireAdmin(usersHandler)))

    log.Println("Server running at http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", mux))
}