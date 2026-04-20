package main

import (
    "ToDoList/handlers"
    "ToDoList/repository"
    //"context"
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "os"

    _ "github.com/lib/pq"
    "github.com/joho/godotenv"
)

func main() {
    godotenv.Load()

    conn := os.Getenv("DB_URL")
    if conn == "" {
        log.Fatal("DB_URL no está definida")
    }

    db, err := sql.Open("postgres", conn)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    repo := repository.New(db)
    taskHandler := handlers.NewTaskHandler(repo)

    // Archivos estáticos (CSS)
    fs := http.FileServer(http.Dir("static"))
    http.Handle("/static/", http.StripPrefix("/static/", fs))

    http.HandleFunc("/", taskHandler.Router)
    http.HandleFunc("/edit/", taskHandler.Router)
    http.HandleFunc("/delete/", taskHandler.Router)


    fmt.Println("Servidor corriendo en http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
