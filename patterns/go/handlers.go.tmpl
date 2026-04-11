package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

{{range .Endpoints}}
// Handle {{.Method}} {{.Path}}
func handle{{.Name}}(w http.ResponseWriter, r *http.Request) {
	log.Printf("{{.Method}} {{.Path}}")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
{{end}}

// handleTasks is the main dispatcher for all requests (for backward compatibility)
func handleTasks(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")

	switch r.Method {
	case "GET":
		if path == "/" || path == "" {
			log.Printf("GET /")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode([]map[string]interface{}{})
		} else {
			log.Printf("GET %s", path)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"id": "task-id"})
		}
	case "POST":
		log.Printf("POST %s", path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": "new-id"})
	case "PATCH":
		log.Printf("PATCH %s", path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"id": "task-id"})
	case "DELETE":
		log.Printf("DELETE %s", path)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func setupRoutes() {
	http.HandleFunc("/tasks", handleTasks)
	http.HandleFunc("/tasks/", handleTasks)
	http.HandleFunc("/", handleTasks)
}
