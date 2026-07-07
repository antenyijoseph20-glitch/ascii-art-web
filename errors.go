package main

import "net/http"

func BadRequest(w http.ResponseWriter) {
	http.Error(
		w,
		"400 Bad Request",
		http.StatusBadRequest,
	)
}

func NotFound(w http.ResponseWriter) {
	http.Error(
		w,
		"404 Not Found",
		http.StatusNotFound,
	)
}

func InternalServerError(w http.ResponseWriter) {
	http.Error(
		w,
		"500 Internal Server Error",
		http.StatusInternalServerError,
	)
}
