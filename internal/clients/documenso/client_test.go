// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package documenso

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestFolderFindFolders(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/folder" {
			http.NotFound(w, r)
			return
		}
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [{
				"id": "fld_1",
				"name": "Contracts",
				"userId": 7,
				"teamId": 3,
				"parentId": null,
				"pinned": false,
				"createdAt": "2026-11-19T10:00:00.000Z",
				"updatedAt": "2026-11-19T10:00:00.000Z",
				"visibility": "EVERYONE",
				"type": "DOCUMENT"
			}],
			"count": 1,
			"currentPage": 1,
			"perPage": 10,
			"totalPages": 1
		}`))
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
