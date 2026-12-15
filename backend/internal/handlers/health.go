package handlers

import "net/http"

// Health reports that the process is up; it checks no dependencies.
func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}
