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
	Method string
	Path   string
	Query  string
	Parts  []string
	Body   map[string]any
	Files  []File
}

type API struct {
	Status    int
	Responses []string
	Received  []Request
}

func Connect(t *testing.T, api *API) *documenso.ClientWithResponses {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := Request{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery}
		raw := readBody(t, r.Body)
		if ct := r.Header.Get("Content-Type"); ct != "" {
			mediaType, params, err := mime.ParseMediaType(ct)
			if err != nil {
				t.Error(err)
			}
			if mediaType == "multipart/form-data" {
				raw = readParts(t, params["boundary"], raw, &got)
			}
		}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &got.Body); err != nil {
				t.Error(err)
			}
		}
		api.Received = append(api.Received, got)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(api.Status)
		if _, err := io.WriteString(w, api.Responses[len(api.Received)-1]); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	c, err := documenso.NewClientWithResponses(srv.URL + "/api/v2")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func readParts(t *testing.T, boundary string, raw []byte, got *Request) []byte {
	var payload []byte
	parts := multipart.NewReader(bytes.NewReader(raw), boundary)
	for {
		p, err := parts.NextPart()
		if err == io.EOF {
			return payload
		}
		if err != nil {
			t.Error(err)
			return payload
		}
		got.Parts = append(got.Parts, p.FormName())
		if p.FormName() == "payload" {
			payload = readBody(t, p)
			continue
		}
		got.Files = append(got.Files, File{Field: p.FormName(), Filename: p.FileName(), ContentType: p.Header.Get("Content-Type"), Data: readBody(t, p)})
	}
}

func readBody(t *testing.T, r io.Reader) []byte {
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Error(err)
	}
	return raw
}

func AssertReceived(t *testing.T, api *API, want ...Request) {
	t.Helper()
	if !reflect.DeepEqual(api.Received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.Received, want)
	}
}

func Ptr[T any](v T) *T {
	return &v
}
