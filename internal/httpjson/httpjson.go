// Package httpjson reads and writes the JSON of the API, so every handler
// answers in the same shape. A failure always looks like this:
//
//	{"error": {"code": "not_found", "message": "note 7 does not exist"}}
package httpjson

import (
	"encoding/json"
	"net/http"
)

// Write sends v with the given status.
func Write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Error sends a failure. code is for programs, message is for people.
func Error(w http.ResponseWriter, status int, code, message string) {
	Write(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

// Read decodes a JSON body of at most 1 MB into v, rejecting unknown fields.
// When it returns false the error answer has already been sent.
func Read(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		Error(w, http.StatusBadRequest, "invalid_body", "the body is not the JSON this route expects: "+err.Error())
		return false
	}
	return true
}
