package response

import (
	"encoding/json"
	"net/http"
)

type envelope struct {
	Data  any `json:"data,omitempty"`
	Meta  any `json:"meta,omitempty"`
	Error any `json:"error,omitempty"`
}

type errorBody struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data any, meta any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Data: data, Meta: meta})
}

func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, data, nil)
}

func Created(w http.ResponseWriter, data any) {
	JSON(w, http.StatusCreated, data, nil)
}

func WithMeta(w http.ResponseWriter, data any, meta any) {
	JSON(w, http.StatusOK, data, meta)
}

func Error(w http.ResponseWriter, status int, message, code string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{
		Error: errorBody{Message: message, Code: code},
	})
}

func BadRequest(w http.ResponseWriter, message string) {
	Error(w, http.StatusBadRequest, message, "bad_request")
}

func Unauthorized(w http.ResponseWriter, message string) {
	Error(w, http.StatusUnauthorized, message, "unauthorized")
}

func NotFound(w http.ResponseWriter, message string) {
	Error(w, http.StatusNotFound, message, "not_found")
}

func Conflict(w http.ResponseWriter, message string) {
	Error(w, http.StatusConflict, message, "conflict")
}

func Internal(w http.ResponseWriter, message string) {
	Error(w, http.StatusInternalServerError, message, "internal_error")
}
