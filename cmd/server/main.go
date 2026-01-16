package main

import (
	"chat-app/internal/database"
	"chat-app/internal/handlers"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

type Config struct {
	DatabaseDSN string `json:"database_dsn"`
	Domain      string `json:"domain"`
	Port        string `json:"port"`
}

var config Config

func loadConfig() {
	file, err := os.Open("config.json")
	if err != nil {
		log.Fatal("Error opening config.json: ", err)
	}
	defer file.Close()
	if err := json.NewDecoder(file).Decode(&config); err != nil {
		log.Fatal("Error decoding config.json: ", err)
	}
}

func restrictDomain(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if config.Domain == "" {
			next(w, r)
			return
		}
		host := strings.ToLower(r.Host)
		if strings.Contains(host, ":") {
			host = strings.Split(host, ":")[0]
		}
		if host != config.Domain {
			http.Error(w, fmt.Sprintf("Forbidden: Access restricted to %s", config.Domain), http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func main() {
	loadConfig()
	database.InitDB(config.DatabaseDSN)

	mux := http.NewServeMux()
	mux.HandleFunc("/register", restrictDomain(handlers.Register))
	mux.HandleFunc("/login", restrictDomain(handlers.Login))
	mux.HandleFunc("/", restrictDomain(handlers.Index))
	mux.HandleFunc("/profile", restrictDomain(handlers.Profile))
	mux.HandleFunc("/ws", restrictDomain(handlers.WSHandler))

	port := config.Port
	if port == "" {
		port = "80"
	}

	fmt.Printf("Server started on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
