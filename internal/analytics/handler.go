package analytics

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	Service *Service
}

// Overview serves the admin dashboard summary. Only 7, 30 and 90 day periods
// are accepted so the query cost stays bounded.
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	days := DefaultDays()
	if value := r.URL.Query().Get("days"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || !ValidDays(parsed) {
			http.Error(w, "invalid days, expected 7, 30 or 90", http.StatusBadRequest)
			return
		}
		days = parsed
	}

	overview, err := h.Service.Overview(days)
	if err != nil {
		log.Printf("analytics API error: %v", err)
		http.Error(w, "Failed to get analytics overview", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(overview); err != nil {
		log.Printf("analytics API encode error: %v", err)
	}
}
