package settings

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Handler struct {
	Service *Service
}

func writeSettingsJSON(w http.ResponseWriter, value SiteSettings) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(value)
}

func writeSettingsError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrInvalidCurrency) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("settings API error: %v", err)
	http.Error(w, "Internal server error", http.StatusInternalServerError)
}

func (h *Handler) GetPublic(w http.ResponseWriter, r *http.Request) {
	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, value)
}

func (h *Handler) GetAdmin(w http.ResponseWriter, r *http.Request) {
	value, err := h.Service.Get()
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, value)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var input UpdateInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	value, err := h.Service.Update(input)
	if err != nil {
		writeSettingsError(w, err)
		return
	}

	writeSettingsJSON(w, value)
}
