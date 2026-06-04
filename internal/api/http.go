package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/syberalexis/id-manager/internal/apperr"
)

// handler is an http.HandlerFunc that may return an error; the wrapper maps it to a response.
type handler func(w http.ResponseWriter, r *http.Request) error

func wrap(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			writeError(w, err)
		}
	}
}

func writeError(w http.ResponseWriter, err error) {
	if e := apperr.As(err); e != nil {
		writeJSON(w, e.Status(), APIError{Error: string(e.Kind), Message: e.Message})
		return
	}
	slog.Error("unhandled error", "err", err)
	writeJSON(w, http.StatusInternalServerError, APIError{Error: "internal", Message: "internal error"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

func decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return apperr.BadRequest("invalid JSON body: " + err.Error())
	}
	return nil
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, apperr.BadRequest("id must be a number")
	}
	return id, nil
}

// notFound returns a not_found error for the given id.
func notFound(kind string, id int64) error {
	return apperr.NotFound("no " + kind + " with id " + strconv.FormatInt(id, 10))
}
