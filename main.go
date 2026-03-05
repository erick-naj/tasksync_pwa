package main

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

type Task struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))
var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./tasks.db")
	if err != nil {
		log.Fatal(err)
	}

	createTable()
	http.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/manifest.json")
	})

	// Servir service worker desde raíz
	http.HandleFunc("/sw.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/sw.js")
	})
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/tasks", tasksHandler)

	log.Println("Servidor en http://localhost:8080")
	//http.ListenAndServe(":8080", nil)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Servidor en puerto:", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func createTable() {
	query := `CREATE TABLE IF NOT EXISTS tasks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL
	);`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	rows, _ := db.Query("SELECT id, name FROM tasks")
	var tasks []Task
	for rows.Next() {
		var t Task
		rows.Scan(&t.ID, &t.Name)
		tasks = append(tasks, t)
	}
	tmpl.Execute(w, tasks)
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		rows, _ := db.Query("SELECT id, name FROM tasks")
		var tasks []Task
		for rows.Next() {
			var t Task
			rows.Scan(&t.ID, &t.Name)
			tasks = append(tasks, t)
		}
		json.NewEncoder(w).Encode(tasks)
	}

	if r.Method == "POST" {
		var task Task
		json.NewDecoder(r.Body).Decode(&task)
		db.Exec("INSERT INTO tasks(name) VALUES(?)", task.Name)
		w.WriteHeader(http.StatusCreated)
	}
}
