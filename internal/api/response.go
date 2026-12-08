package api

import "net/http"

// ErrorBody mengikuti format error seragam PRD:
// { "error": { "code": "JOB_NOT_FOUND", "message": "..." } }
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail berisi kode error dan pesan yang aman untuk client (tanpa stack trace/internal detail).
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteJSON menulis response JSON dengan status HTTP tertentu.
// TODO (M4): Set header Content-Type: application/json, WriteHeader(status), dan json.NewEncoder(w).Encode(data).
func WriteJSON(w http.ResponseWriter, status int, data any) {
	panic("TODO: implement WriteJSON()")
}

// WriteError menulis response error terstandar.
// TODO (M4): Bungkus code & message ke ErrorBody lalu panggil WriteJSON.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	panic("TODO: implement WriteError()")
}
