package api

import "net/http"

// WriteError permite que handlers de outros pacotes mantenham o formato de erro comum.
func WriteError(w http.ResponseWriter, status int, message string) {
	writeError(w, status, message)
}

// WriteJSON permite que handlers de outros pacotes mantenham a serialização JSON comum.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	writeJSON(w, status, value)
}
