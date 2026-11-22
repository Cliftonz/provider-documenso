// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package testkit

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"

	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

func TestRecordsQueryAndJSONBody(t *testing.T) {
	api := &API{Status: http.StatusOK, Responses: []string{`{}`, `{}`}}
	c := Connect(t, api)
	if _, err := c.FolderFindFoldersWithResponse(t.Context(), &documenso.FolderFindFoldersParams{Page: Ptr[float32](2)}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.FolderCreateFolderWithResponse(t.Context(), documenso.FolderCreateFolderJSONRequestBody{Name: "Contracts"}); err != nil {
		t.Fatal(err)
	}
	AssertReceived(t, api,
		Request{Method: http.MethodGet, Path: "/api/v2/folder", Query: "page=2"},
		Request{Method: http.MethodPost, Path: "/api/v2/folder/create", Body: map[string]any{"name": "Contracts"}},
	)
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
	api := &API{Status: http.StatusOK, Responses: []string{`{}`}}
	if _, err := Connect(t, api).EnvelopeCreateWithBodyWithResponse(t.Context(), w.FormDataContentType(), &body); err != nil {
		t.Fatal(err)
	}
	AssertReceived(t, api, Request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/create",
		Parts:  []string{"payload", "files"},
		Body:   map[string]any{"title": "NDA"},
		Files:  []File{{Field: "files", Filename: "nda.pdf", ContentType: "application/pdf", Data: []byte("%PDF")}},
	})
}
