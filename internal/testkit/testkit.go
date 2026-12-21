// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package testkit

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

type File struct {
	Field       string
	Filename    string
	ContentType string
	Data        []byte
}

type Request struct {
	Method     string
	Path       string
	Query      string
	FormFields []string
	Body       map[string]any
	Files      []File
}

type Server struct {
	Status    int
	Statuses  []int
	Responses []string
	Received  []Request
}

func Connect(t testing.TB, srv *Server) *documenso.ClientWithResponses {
	t.Helper()
	served := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, err := record(t, r); err != nil {
			t.Error(err)
		} else {
			srv.Received = append(srv.Received, got)
		}
		w.Header().Set("Content-Type", "application/json")
		status := srv.Status
		if served < len(srv.Statuses) {
			status = srv.Statuses[served]
		}
		w.WriteHeader(status)
		if _, err := io.WriteString(w, srv.Responses[served]); err != nil {
			t.Error(err)
		}
		served++
	}))
	t.Cleanup(ts.Close)
	c, err := documenso.NewClientWithResponses(ts.URL + "/api/v2")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func record(t testing.TB, r *http.Request) (Request, error) {
	got := Request{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery}
	raw := readBody(t, r.Body)
	if ct := r.Header.Get("Content-Type"); ct != "" {
		mediaType, params, err := mime.ParseMediaType(ct)
		if err != nil {
			return got, err
		}
		if mediaType == "multipart/form-data" {
			if raw, err = extractPayload(t, params["boundary"], raw, &got); err != nil {
				return got, err
			}
		}
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &got.Body); err != nil {
			t.Error(err)
		}
	}
	return got, nil
}

func extractPayload(t testing.TB, boundary string, raw []byte, got *Request) ([]byte, error) {
	var payload []byte
	parts := multipart.NewReader(bytes.NewReader(raw), boundary)
	for {
		p, err := parts.NextPart()
		if err == io.EOF {
			return payload, nil
		}
		if err != nil {
			return nil, err
		}
		got.FormFields = append(got.FormFields, p.FormName())
		if p.FormName() == "payload" {
			payload = readBody(t, p)
			continue
		}
		got.Files = append(got.Files, File{Field: p.FormName(), Filename: p.FileName(), ContentType: p.Header.Get("Content-Type"), Data: readBody(t, p)})
	}
}

func readBody(t testing.TB, r io.Reader) []byte {
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Error(err)
	}
	return raw
}

func AssertReceived(t *testing.T, srv *Server, want ...Request) {
	t.Helper()
	if !reflect.DeepEqual(srv.Received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", srv.Received, want)
	}
}

func Encode(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func Ptr[T any](v T) *T {
	return &v
}
