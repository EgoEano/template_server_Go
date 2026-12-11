package utils

import (
	"encoding/json"
	"net/http"
)

type Middleware func(http.Handler) http.Handler

type apiResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data"`
	Error   string `json:"error"`
}

func NetChain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func HandleRoute(
	mux *http.ServeMux,
	pattern string,
	mws []Middleware,
	handler func(http.ResponseWriter, *http.Request),
) {
	var h http.Handler = http.HandlerFunc(handler)
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	mux.Handle(pattern, h)
}

func SendJSON(w http.ResponseWriter, status int, data any, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(apiResponse{
		Success: status >= 200 && status < 300,
		Data:    data,
		Error:   message,
	})
}
