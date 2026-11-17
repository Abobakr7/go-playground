package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

const maxBodyByte = 1 << 20 // 1 MiB

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field"`
}

type errorBody struct {
	Error apiError `json:"error"`
}

func writeJson(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encoded response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJson(w, status, errorBody{Error: apiError{Code: code, Message: msg}})
}

var errTrailingData = errors.New("body must contain a single JSON object")

func decodeJson(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyByte)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errTrailingData
	}

	return nil
}

func writeDecodeError(w http.ResponseWriter, err error) {
	var (
		syntaxErr *json.SyntaxError
		typeErr   *json.UnmarshalTypeError
		maxErr    *http.MaxBytesError
	)

	switch {
	case errors.As(err, &maxErr):
		writeError(w, http.StatusRequestEntityTooLarge, "body_too_large", fmt.Sprintf("request body must not exceed %d bytes", maxErr.Limit))
	case errors.As(err, &syntaxErr):
		writeError(w, http.StatusBadRequest, "invalid_json", fmt.Sprintf("malformed JSON at position %d", syntaxErr.Offset))
	case errors.As(err, &typeErr):
		writeError(w, http.StatusBadRequest, "invalid_json", fmt.Sprintf("field %q has the wrong type", typeErr.Field))
	case errors.Is(err, io.EOF):
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must not be empty")
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		writeError(w, http.StatusBadRequest, "invalid_json", "unkown field "+strings.TrimPrefix(err.Error(), "json: unkown field "))
	default:
		writeError(w, http.StatusInternalServerError, "invalid_json", err.Error())
	}
}
