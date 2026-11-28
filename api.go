package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

// maxBody caps request bodies, so a runaway client cannot fill memory on the phone.
const maxBody = 1 << 20

// recordID reads {id} from the path; anything but a positive integer is the caller's fault (400).
func recordID(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	return id, err == nil && id > 0
}

// readBody decodes the request into one record. Unknown fields are rejected, so a typo like
// "wrod" fails loudly instead of silently storing an empty word.
func readBody[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var rec T
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	err := dec.Decode(&rec)
	return rec, err
}

// writeStoreError maps data-layer errors to status codes; only our own validation text goes out.
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errNotFound):
		writeError(w, http.StatusNotFound, "unknown id")
	default:
		log.Printf("store: %v", err)
		writeError(w, http.StatusInternalServerError, "data not readable or writable")
	}
}

// The five handlers below serve every table the same way, so inventory, lyrics and tasks cannot drift apart.

func handleList[T any](tb *table[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		recs, err := tb.list()
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, recs)
	}
}

func handleGet[T any](tb *table[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recordID(r)
		if !ok {
			writeError(w, http.StatusBadRequest, "id is not a positive number")
			return
		}
		rec, err := tb.get(id)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, rec)
	}
}

// handleCreate answers 201 with the stored record and its Location, since the ID is assigned here.
func handleCreate[T any](tb *table[T], base string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		in, err := readBody[T](w, r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "body is not a valid record")
			return
		}
		rec, err := tb.create(in)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		w.Header().Set("Location", fmt.Sprintf("%s/%d", base, *tb.id(&rec)))
		writeJSON(w, http.StatusCreated, rec)
	}
}

// handleUpdate replaces the whole record (PUT); the ID comes from the path, not the body.
func handleUpdate[T any](tb *table[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recordID(r)
		if !ok {
			writeError(w, http.StatusBadRequest, "id is not a positive number")
			return
		}
		in, err := readBody[T](w, r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "body is not a valid record")
			return
		}
		rec, err := tb.update(id, in)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, rec)
	}
}

// handleDelete answers 204 without body; it is the only success response that is not JSON.
func handleDelete[T any](tb *table[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recordID(r)
		if !ok {
			writeError(w, http.StatusBadRequest, "id is not a positive number")
			return
		}
		if err := tb.remove(id); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
