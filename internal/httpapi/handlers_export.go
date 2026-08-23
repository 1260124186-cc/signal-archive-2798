package httpapi

import (
	"example.com/signalarchive/internal/format"
	"net/http"
	"strconv"
)

func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	query, err := parseQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	// Export only records that have finished review. The caller may not
	// constrain the snapshot to pending records, so clear any client-supplied
	// state filter and let the export service apply the reviewed-only gate.
	query.State = ""
	bundle, err := s.services.Export.Bundle(r.Context(), query)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	content, err := s.services.Export.Build(r.Context(), query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if r.URL.Query().Get("format") == "csv" {
		content, err = format.CSV(bundle.Records)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		w.Header().Set("content-type", "text/csv")
	} else {
		w.Header().Set("content-type", "application/x-ndjson")
	}
	w.Header().Set("x-record-count", strconv.Itoa(len(bundle.Records)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(content))
}
