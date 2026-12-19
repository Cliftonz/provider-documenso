// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package documenso

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestFolderFindFolders(t *testing.T) {
	var gotPath, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": [{"name": "Contracts"}]}`))
	}))
	defer srv.Close()

	c, err := NewClientWithResponses(srv.URL+"/api/v2", WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "api_secret")
		return nil
	}))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := c.FolderFindFoldersWithResponse(context.Background(), &FolderFindFoldersParams{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.JSON200 == nil {
		t.Fatalf("status %d, body %s", resp.StatusCode(), resp.Body)
	}
	if len(resp.JSON200.Data) != 1 || resp.JSON200.Data[0].Name != "Contracts" {
		t.Errorf("data = %+v, want one folder named Contracts", resp.JSON200.Data)
	}
	if gotPath != "/api/v2/folder" {
		t.Errorf("path = %q, want /api/v2/folder", gotPath)
	}
	if gotAuth != "api_secret" {
		t.Errorf("Authorization = %q, want api_secret", gotAuth)
	}
}

func TestGeneratedClientStartsWithBoilerplate(t *testing.T) {
	boilerplate, err := os.ReadFile("../../../hack/boilerplate.go.txt")
	if err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile("client.gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(generated), string(boilerplate)) {
		t.Errorf("client.gen.go does not start with hack/boilerplate.go.txt")
	}
}

func TestFolderUpdateFolderRequestSendsExplicitNullParentID(t *testing.T) {
	var req FolderUpdateFolderJSONRequestBody
	if err := json.Unmarshal([]byte(`{"folderId":"fld_1","data":{"parentId":null}}`), &req); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"parentId":null`) {
		t.Errorf("marshaled %s, want \"parentId\":null", b)
	}
}

func TestEnvelopeUseRedistributeCancel(t *testing.T) {
	type call struct{ method, path, contentType string }
	var calls []call
	bodies := map[string]string{
		"/api/v2/envelope/use":          `{"id":"env_1","recipients":[]}`,
		"/api/v2/envelope/redistribute": `{"success":true,"id":"env_1","recipients":[]}`,
		"/api/v2/envelope/cancel":       `{"success":true}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, call{r.Method, r.URL.Path, r.Header.Get("Content-Type")})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(bodies[r.URL.Path]))
	}))
	defer srv.Close()

	c, err := NewClientWithResponses(srv.URL + "/api/v2")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	var form bytes.Buffer
	mw := multipart.NewWriter(&form)
	if err := mw.WriteField("payload", `{"envelopeId":"env_1"}`); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	use, err := c.EnvelopeUseWithBodyWithResponse(ctx, mw.FormDataContentType(), &form)
	if err != nil {
		t.Fatal(err)
	}
	if use.JSON200 == nil || use.JSON200.Id != "env_1" {
		t.Errorf("use status %d, body %s, want id env_1", use.StatusCode(), use.Body)
	}

	redistribute, err := c.EnvelopeRedistributeWithResponse(ctx, EnvelopeRedistributeJSONRequestBody{EnvelopeId: "env_1", Recipients: []float32{1}})
	if err != nil {
		t.Fatal(err)
	}
	if redistribute.JSON200 == nil || !redistribute.JSON200.Success || redistribute.JSON200.Id != "env_1" {
		t.Errorf("redistribute status %d, body %s, want success for env_1", redistribute.StatusCode(), redistribute.Body)
	}

	cancel, err := c.EnvelopeCancelWithResponse(ctx, EnvelopeCancelJSONRequestBody{EnvelopeId: "env_1"})
	if err != nil {
		t.Fatal(err)
	}
	if cancel.JSON200 == nil || !cancel.JSON200.Success {
		t.Errorf("cancel status %d, body %s, want success", cancel.StatusCode(), cancel.Body)
	}

	if len(calls) != 3 {
		t.Fatalf("calls = %+v, want 3", calls)
	}
	for i, want := range []call{
		{http.MethodPost, "/api/v2/envelope/use", "multipart/form-data"},
		{http.MethodPost, "/api/v2/envelope/redistribute", "application/json"},
		{http.MethodPost, "/api/v2/envelope/cancel", "application/json"},
	} {
		got := calls[i]
		if got.method != want.method || got.path != want.path || !strings.HasPrefix(got.contentType, want.contentType) {
			t.Errorf("call %d = %+v, want %s %s %s", i, got, want.method, want.path, want.contentType)
		}
	}
}
