package httpapi

import (
	"encoding/json"
	"errors"
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/transport"
	"net/http"
)

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, err error) {
	message := err.Error()
	if errors.Is(err, domain.ErrNotFound) {
		status = http.StatusNotFound
	}
	if errors.Is(err, domain.ErrDuplicate) {
		status = http.StatusConflict
	}
	if errors.Is(err, domain.ErrInvalidState) {
		status = http.StatusConflict
	}
	if errors.Is(err, domain.ErrEmptyResult) {
		status = http.StatusNotFound
	}
	writeJSON(w, status, transport.ErrorResponse{Error: message})
}
