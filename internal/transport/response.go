package transport

import "example.com/signalarchive/internal/domain"

type ErrorResponse struct {
	Error string `json:"error"`
}
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}
type RecordResponse struct {
	Record domain.SignalRecord `json:"record"`
}
type ExportResponse struct {
	Content string `json:"content"`
	Count   int    `json:"count"`
}
