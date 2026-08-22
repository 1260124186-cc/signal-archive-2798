package httpapi

import (
	"example.com/signalarchive/internal/transport"
	"net/http"
	"strings"
)

func (s *Server) review(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	prefix := "/v1/records/"
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, prefix), "/review")
	if id == "" || id == r.URL.Path {
		writeJSON(w, http.StatusBadRequest, transport.ErrorResponse{Error: "record id is required"})
		return
	}
	var input transport.ReviewRequest
	if !decode(w, r, &input) {
		return
	}
	record, err := s.services.Review.Apply(r.Context(), id, input.Domain(id))
	if err != nil {
		writeReviewError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, transport.RecordResponse{Record: record})
}

func writeReviewError(w http.ResponseWriter, err error) {
	writeError(w, http.StatusBadRequest, err)
}
