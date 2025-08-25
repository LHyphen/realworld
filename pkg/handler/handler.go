package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
	"strings"
)

func Get[Req any, Res any](r *mux.Router, path string, handler func(context.Context, Req) (Res, error)) {
	r.NewRoute().Methods(http.MethodGet).Path(path).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Req

		params, err := getFormValues(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		vars := mux.Vars(r)
		for k, v := range vars {
			params[k] = v
		}

		if len(params) > 0 {
			err = json.NewDecoder(bytes.NewBuffer(must(json.Marshal(params)))).Decode(&req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
		}

		res, err := handler(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
}

func Post[Req any, Res any](r *mux.Router, path string, handler func(context.Context, Req) (Res, error)) {
	r.NewRoute().Methods(http.MethodPost).Path(path).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Req

		vars := mux.Vars(r)
		if len(vars) > 0 {
			err := json.NewDecoder(bytes.NewBuffer(must(json.Marshal(vars)))).Decode(&req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		res, err := handler(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
}

func Put[Req any, Res any](r *mux.Router, path string, handler func(context.Context, Req) (Res, error)) {
	r.NewRoute().Methods(http.MethodPut).Path(path).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Req

		vars := mux.Vars(r)
		if len(vars) > 0 {
			err := json.NewDecoder(bytes.NewBuffer(must(json.Marshal(vars)))).Decode(&req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		res, err := handler(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
}

func Delete[Req any, Res any](r *mux.Router, path string, handler func(context.Context, Req) (Res, error)) {
	r.NewRoute().Methods(http.MethodDelete).Path(path).HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Req

		vars := mux.Vars(r)
		if len(vars) > 0 {
			err := json.NewDecoder(bytes.NewBuffer(must(json.Marshal(vars)))).Decode(&req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
			}
		}

		res, err := handler(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
}

const (
	arraySuffix = "[]"
	// most servers and clients have a limit of 8192 bytes (8 KB)
	// one parameter at least take 4 chars, for example `?a=b&c=d`
	maxFormParamCount = 2048
	maxMemory         = 32 << 20 // 32MB
)

func getFormValues(r *http.Request) (map[string]any, error) {
	// GetFormValues returns the form values supporting three array notation formats:
	//  1. Standard notation: /api?names=alice&names=bob
	//  2. Comma notation: /api?names=alice,bob
	//  3. Bracket notation: /api?names[]=alice&names[]=bob

	if err := r.ParseForm(); err != nil {
		return nil, err
	}

	if err := r.ParseMultipartForm(maxMemory); err != nil {
		if !errors.Is(err, http.ErrNotMultipart) {
			return nil, err
		}
	}

	var n int
	params := make(map[string]any, len(r.Form))
	for name, values := range r.Form {
		filtered := make([]string, 0, len(values))
		for _, v := range values {
			if n < maxFormParamCount {
				filtered = append(filtered, v)
				n++
			} else {
				return nil, fmt.Errorf("too many form values, error: %s", r.Form.Encode())
			}
		}

		if len(filtered) > 0 {
			if strings.HasSuffix(name, arraySuffix) {
				name = name[:len(name)-2]
			}
			params[name] = filtered
		}
	}

	return params, nil
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
