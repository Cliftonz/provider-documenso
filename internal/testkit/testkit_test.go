// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package testkit

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"reflect"
	"strings"
	"testing"

	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

func TestRecordsQueryAndJSONBody(t *testing.T) {
	srv := &Server{Status: http.StatusOK, Responses: []string{`{}`, `{}`}}
	c := Connect(t, srv)
	if _, err := c.FolderFindFoldersWithResponse(t.Context(), &documenso.FolderFindFoldersParams{Page: Ptr[float32](2)}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FolderCreateFolderWithResponse(t.Context(), documenso.FolderCreateFolderJSONRequestBody{Name: "Contracts"}); err != nil {
		t.Fatal(err)
	}
	AssertReceived(t, srv,
		Request{Method: http.MethodGet, Path: "/api/v2/folder", Query: "page=2"},
		Request{Method: http.MethodPost, Path: "/api/v2/folder/create", Body: map[string]any{"name": "Contracts"}},
	)
}

func TestServesEachResponseWithItsOwnStatus(t *testing.T) {
	cases := map[string]struct {
		srv  *Server
		want []int
	}{
		"StatusPerResponse": {
			srv:  &Server{Statuses: []int{http.StatusOK, http.StatusInternalServerError}, Responses: []string{`{}`, `{}`}},
			want: []int{http.StatusOK, http.StatusInternalServerError},
		},
		"FallsBackToStatusPastStatuses": {
			srv:  &Server{Status: http.StatusOK, Statuses: []int{http.StatusInternalServerError}, Responses: []string{`{}`, `{}`}},
			want: []int{http.StatusInternalServerError, http.StatusOK},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c := Connect(t, tc.srv)
			got := make([]int, len(tc.srv.Responses))
			for i := range got {
				resp, err := c.FolderFindFoldersWithResponse(t.Context(), &documenso.FolderFindFoldersParams{})
				if err != nil {
					t.Fatal(err)
				}
				got[i] = resp.StatusCode()
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("statuses = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRecordsMultipartPayloadAndFiles(t *testing.T) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if err := w.WriteField("payload", `{"title":"NDA"}`); err != nil {
		t.Fatal(err)
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="files"; filename="nda.pdf"`)
	h.Set("Content-Type", "application/pdf")
	part, err := w.CreatePart(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("%PDF")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	srv := &Server{Status: http.StatusOK, Responses: []string{`{}`}}
	if _, err := Connect(t, srv).EnvelopeCreateWithBodyWithResponse(t.Context(), w.FormDataContentType(), &body); err != nil {
		t.Fatal(err)
	}
	AssertReceived(t, srv, Request{
		Method:     http.MethodPost,
		Path:       "/api/v2/envelope/create",
		FormFields: []string{"payload", "files"},
		Body:       map[string]any{"title": "NDA"},
		Files:      []File{{Field: "files", Filename: "nda.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	})
}

type errorRecorder struct {
	testing.TB
	errors int
}

func (r *errorRecorder) Error(...any) {
	r.errors++
}

func TestReportsUnreadableMultipartWithoutRecording(t *testing.T) {
	cases := map[string]struct {
		contentType string
		body        string
	}{
		"BadContentType": {contentType: "multipart/form-data; =bad", body: "x"},
		"BadPart":        {contentType: "multipart/form-data; boundary=b", body: "--b\r\nno-terminator"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := &errorRecorder{TB: t}
			srv := &Server{Status: http.StatusOK, Responses: []string{`{}`}}
			resp, err := Connect(rec, srv).EnvelopeCreateWithBodyWithResponse(t.Context(), tc.contentType, strings.NewReader(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode() != http.StatusOK {
				t.Errorf("status = %d, want %d", resp.StatusCode(), http.StatusOK)
			}
			if rec.errors != 1 {
				t.Errorf("reported errors = %d, want 1", rec.errors)
			}
			AssertReceived(t, srv)
		})
	}
}

func TestEncodeMarshalsJSON(t *testing.T) {
	if got := Encode(t, map[string]int{"a": 1}); got != `{"a":1}` {
		t.Errorf("Encode = %s, want {\"a\":1}", got)
	}
}
