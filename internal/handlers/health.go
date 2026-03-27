package handlers

import (
	"RestAPI/internal/storage"
	"encoding/json"
	"net/http"
	"os"
	"runtime"
	"time"
)

type HealthHandlers struct {
	Store storage.Storage
}

func NewHealthHandlers(s storage.Storage) *HealthHandlers {
	return &HealthHandlers{Store: s}
}

func (h *HealthHandlers) CheckHealth(w http.ResponseWriter, r *http.Request) {
	_, err := h.Store.List()
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "false")
		return
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	hostname, _ := os.Hostname()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"hostname":  hostname,
		"gorutines": runtime.NumGoroutine(),
		"memory":    float64(mem.Alloc) / 1024 / 1024,
		"status":    http.StatusOK,
		"cpu":       runtime.NumCPU(),
		"timestamp": time.Now().Unix(),
	})
}
