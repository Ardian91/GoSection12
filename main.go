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
    mux.HandleFunc("GET /{$}", indexHandler)
    mux.HandleFunc("/create", createHandler)
    mux.HandleFunc("/edit", editHandler)
    mux.HandleFunc("/delete", deleteHandler)

    log.Println("Server running at http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", mux))
}