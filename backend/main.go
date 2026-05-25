package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
)

type Item struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Reason   string `json:"reason"`
	Status   string `json:"status"`
	Disabled bool   `json:"disabled"`
}

type UpdateRequest struct {
	IDs    []int  `json:"ids"`
	Reason string `json:"reason"`
	Status string `json:"status"`
}

var mu sync.Mutex

func main() {
	http.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			return
		}

		mu.Lock()
		defer mu.Unlock()

		file, err := os.Open("../data.json")
		if err != nil {
			http.Error(w, "Could not read data file", http.StatusInternalServerError)
			return
		}
		defer file.Close()

		byteValue, _ := io.ReadAll(file)
		var items []Item
		json.Unmarshal(byteValue, &items)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(items)
	})

	http.HandleFunc("/api/update-status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			return
		}

		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req UpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		mu.Lock()
		defer mu.Unlock()

		// Read current data
		file, err := os.ReadFile("../data.json")
		if err != nil {
			http.Error(w, "Could not read data file", http.StatusInternalServerError)
			return
		}

		var items []Item
		json.Unmarshal(file, &items)

		// Update items
		idMap := make(map[int]bool)
		for _, id := range req.IDs {
			idMap[id] = true
		}

		for i := range items {
			if idMap[items[i].ID] && items[i].Status == "รออนุมัติ" {
				items[i].Status = req.Status
				items[i].Reason = req.Reason
				items[i].Disabled = true // Disable after update as requested
			}
		}

		// Write back to file
		newData, _ := json.MarshalIndent(items, "", "  ")
		if err := os.WriteFile("../data.json", newData, 0644); err != nil {
			http.Error(w, "Could not update data file", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "Success"})
	})

	fmt.Println("Server starting at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
