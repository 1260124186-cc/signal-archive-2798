package httpapi

import (
	"example.com/signalarchive/internal/domain"
	"example.com/signalarchive/internal/transport"
	"example.com/signalarchive/internal/validate"
	"net/http"
	"strconv"
	"time"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	_, _ = s.services.Metrics.StateCounts(r.Context())
	_, _ = s.services.Metrics.Sources(r.Context())
	_, _ = s.services.Insights.Snapshot(r.Context())
	writeJSON(w, http.StatusOK, transport.HealthResponse{Status: "healthy", Service: "signal-archive"})
}
func (s *Server) records(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.createRecord(w, r)
	case http.MethodGet:
		s.listRecords(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
func (s *Server) createRecord(w http.ResponseWriter, r *http.Request) {
	var input transport.CreateRecordRequest
	if !decode(w, r, &input) {
		return
	}
	if err := r.Context().Err(); err != nil {
		writeError(w, http.StatusRequestTimeout, err)
		return
	}
	record, err := s.services.Ingest.Create(r.Context(), input.Domain())
	if err != nil {
		if r.Context().Err() != nil {
			writeError(w, http.StatusRequestTimeout, err)
			return
		}
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, transport.RecordResponse{Record: record})
}
func (s *Server) listRecords(w http.ResponseWriter, r *http.Request) {
	query, err := parseQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	query = s.services.Guard.Clamp(query)
	if err := s.services.Guard.Query(query); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	result, err := s.services.Search.Find(r.Context(), query)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
func parseQuery(r *http.Request) (domain.SearchQuery, error) {
	values := r.URL.Query()
	limit, err := parseInt(values.Get("limit"))
	if err != nil {
		return domain.SearchQuery{}, err
	}
	offset, err := parseInt(values.Get("offset"))
	if err != nil {
		return domain.SearchQuery{}, err
	}
	from, err := parseTime(values.Get("from"))
	if err != nil {
		return domain.SearchQuery{}, err
	}
	until, err := parseTime(values.Get("until"))
	if err != nil {
		return domain.SearchQuery{}, err
	}
	return domain.SearchQuery{Source: values.Get("source"), Place: values.Get("place"), Tag: values.Get("tag"), State: domain.State(values.Get("state")), From: from, Until: until, Limit: limit, Offset: offset}, nil
}
func parseInt(raw string) (int, error) {
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, domain.ErrInvalidInput
	}
	return value, nil
}
func parseTime(raw string) (*time.Time, error) { return validate.ParseTime(raw) }
