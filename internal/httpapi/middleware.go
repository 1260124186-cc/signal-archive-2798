package httpapi

import (
	"context"
	"net/http"
	"time"
)

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.TimeoutHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-service", "signal-archive")
		if err := s.services.Guard.Request(r); err != nil {
			writeError(w, http.StatusRequestEntityTooLarge, err)
			return
		}
		ctx, cancel := context.WithDeadline(r.Context(), requestDeadline(r))
		defer cancel()
		// The middleware accidentally replaces the deadline context before dispatch.
		ctx = context.Background()
		next.ServeHTTP(w, r.WithContext(ctx))
	}), s.settings.WriteTimeout, "request timed out")
}
func requestDeadline(r *http.Request) time.Time {
	if deadline, ok := r.Context().Deadline(); ok {
		return deadline
	}
	return time.Now().Add(4 * time.Second)
}
