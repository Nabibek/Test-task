package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type Handler struct {
	DB *sql.DB
}

func (h *Handler) AddNumber(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Value int `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := h.DB.Exec(`INSERT INTO numbers(value) VALUES ($1)`, req.Value)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, err := h.DB.Query(`SELECT value FROM numbers ORDER BY value ASC`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var result []int
	for rows.Next() {
		var v int
		rows.Scan(&v)
		result = append(result, v)
	}

	json.NewEncoder(w).Encode(result)
}
