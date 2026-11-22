// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package folder

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/folder/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

const (
	folderID      = "fld_1"
	folderName    = "Contracts"
	listQuery     = "page=1&perPage=100"
	contractsJSON = `{"id":"fld_1","name":"Contracts","userId":3,"teamId":7,"parentId":"fld_parent","pinned":false,"createdAt":"2026-11-01T00:00:00.000Z","updatedAt":"2026-11-02T00:00:00.000Z","visibility":"EVERYONE","type":"DOCUMENT"}`
)

type request struct {
	Method string
	Path   string
	Query  string
	Body   map[string]any
}

type fakeAPI struct {
	status    int
	responses []string
	received  []request
}

func connectTo(t *testing.T, api *fakeAPI) *external {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		var body map[string]any
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Error(err)
			}
		}
		api.received = append(api.received, request{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Body: body})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(api.status)
		_, _ = io.WriteString(w, api.responses[len(api.received)-1])
	}))
	t.Cleanup(srv.Close)
	c, err := documenso.NewClientWithResponses(srv.URL + "/api/v2")
	if err != nil {
		t.Fatal(err)
	}
	return &external{client: c}
}

func list(totalPages int, folders ...string) string {
	return `{"data":[` + strings.Join(folders, ",") + `],"count":1,"currentPage":1,"perPage":100,"totalPages":` + strconv.Itoa(totalPages) + `}`
}

func newFolder(externalName string, fp v1alpha1.FolderParameters) *v1alpha1.Folder {
	cr := &v1alpha1.Folder{Spec: v1alpha1.FolderSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func ptr[T any](v T) *T {
	return &v
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), newFolder("", v1alpha1.FolderParameters{Name: folderName}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNotInListDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{list(1, strings.Replace(contractsJSON, folderID, "fld_other", 1))}}
	got, err := connectTo(t, api).Observe(t.Context(), newFolder(folderID, v1alpha1.FolderParameters{Name: folderName}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: "/api/v2/folder", Query: listQuery})
}

func TestObserveListServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Observe(t.Context(), newFolder(folderID, v1alpha1.FolderParameters{Name: folderName}))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveFindsFolderOnLaterPage(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{
		list(2, strings.Replace(contractsJSON, folderID, "fld_other", 1)),
		list(2, contractsJSON),
	}}
	got, err := connectTo(t, api).Observe(t.Context(), newFolder(folderID, v1alpha1.FolderParameters{Name: folderName}))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceExists {
		t.Errorf("observation = %+v, want resource to exist", got)
	}
	assertReceived(t, api,
		request{Method: http.MethodGet, Path: "/api/v2/folder", Query: listQuery},
		request{Method: http.MethodGet, Path: "/api/v2/folder", Query: "page=2&perPage=100"},
	)
}

func TestObserveExistingFolderLateInitializes(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{list(1, contractsJSON)}}
	cr := newFolder(folderID, v1alpha1.FolderParameters{Name: folderName, ParentID: ptr("fld_parent")})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	wantSpec := v1alpha1.FolderParameters{Name: folderName, ParentID: ptr("fld_parent"), Type: ptr("DOCUMENT"), Visibility: ptr("EVERYONE"), Pinned: ptr(false)}
	if !reflect.DeepEqual(cr.Spec.ForProvider, wantSpec) {
		t.Errorf("forProvider = %+v, want %+v", cr.Spec.ForProvider, wantSpec)
	}
	wantAt := v1alpha1.FolderObservation{
		ID:         folderID,
		Name:       folderName,
		ParentID:   ptr("fld_parent"),
		Type:       "DOCUMENT",
		Visibility: "EVERYONE",
		Pinned:     false,
		UserID:     3,
		TeamID:     7,
		CreatedAt:  "2026-11-01T00:00:00.000Z",
		UpdatedAt:  "2026-11-02T00:00:00.000Z",
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, wantAt) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, wantAt)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
}

func TestObserveUpToDateComparesMutableFields(t *testing.T) {
	matching := v1alpha1.FolderParameters{Name: folderName, ParentID: ptr("fld_parent"), Type: ptr("DOCUMENT"), Visibility: ptr("EVERYONE"), Pinned: ptr(false)}
	with := func(edit func(*v1alpha1.FolderParameters)) v1alpha1.FolderParameters {
		fp := matching
		edit(&fp)
		return fp
	}
	cases := map[string]struct {
		remote string
		spec   v1alpha1.FolderParameters
		want   bool
	}{
		"Matching": {
			remote: contractsJSON,
			spec:   matching,
			want:   true,
		},
		"BothAtRoot": {
			remote: strings.Replace(contractsJSON, `"fld_parent"`, "null", 1),
			spec:   with(func(fp *v1alpha1.FolderParameters) { fp.ParentID = nil }),
			want:   true,
		},
		"NameDiffers": {
			remote: contractsJSON,
			spec:   with(func(fp *v1alpha1.FolderParameters) { fp.Name = "Invoices" }),
			want:   false,
		},
		"ParentDiffers": {
			remote: contractsJSON,
			spec:   with(func(fp *v1alpha1.FolderParameters) { fp.ParentID = ptr("fld_other") }),
			want:   false,
		},
		"ParentOmittedButSetRemotely": {
			remote: contractsJSON,
			spec:   with(func(fp *v1alpha1.FolderParameters) { fp.ParentID = nil }),
			want:   false,
		},
		"VisibilityDiffers": {
			remote: contractsJSON,
			spec:   with(func(fp *v1alpha1.FolderParameters) { fp.Visibility = ptr("ADMIN") }),
			want:   false,
		},
		"PinnedDiffers": {
			remote: contractsJSON,
			spec:   with(func(fp *v1alpha1.FolderParameters) { fp.Pinned = ptr(true) }),
			want:   false,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{status: http.StatusOK, responses: []string{list(1, tc.remote)}}
			got, err := connectTo(t, api).Observe(t.Context(), newFolder(folderID, tc.spec))
			if err != nil {
				t.Fatal(err)
			}
			if got.ResourceUpToDate != tc.want {
				t.Errorf("ResourceUpToDate = %v, want %v", got.ResourceUpToDate, tc.want)
			}
		})
	}
}

func TestCreatePostsFolderAndSetsExternalName(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{contractsJSON}}
	cr := newFolder("", v1alpha1.FolderParameters{Name: folderName, ParentID: ptr("fld_parent"), Type: ptr("DOCUMENT"), Visibility: ptr("ADMIN"), Pinned: ptr(true)})
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != folderID {
		t.Errorf("external-name = %q, want %q", got, folderID)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/folder/create",
		Body:   map[string]any{"name": folderName, "parentId": "fld_parent", "type": "DOCUMENT"},
	})
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Create(t.Context(), newFolder("", v1alpha1.FolderParameters{Name: "x"}))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestUpdatePostsMutableFields(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{contractsJSON}}
	cr := newFolder(folderID, v1alpha1.FolderParameters{Name: folderName, ParentID: ptr("fld_parent"), Type: ptr("DOCUMENT"), Visibility: ptr("ADMIN"), Pinned: ptr(true)})
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/folder/update",
		Body: map[string]any{
			"folderId": folderID,
			"data":     map[string]any{"name": folderName, "parentId": "fld_parent", "visibility": "ADMIN", "pinned": true},
		},
	})
}

func TestUpdateSetsAtProviderFromResponse(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"id":"fld_1","name":"Invoices","userId":3,"teamId":7,"parentId":null,"pinned":true,"createdAt":"2026-11-01T00:00:00.000Z","updatedAt":"2026-11-03T00:00:00.000Z","visibility":"ADMIN","type":"DOCUMENT"}`}}
	cr := newFolder(folderID, v1alpha1.FolderParameters{Name: "Invoices", Type: ptr("DOCUMENT"), Visibility: ptr("ADMIN"), Pinned: ptr(true)})
	cr.Status.AtProvider = v1alpha1.FolderObservation{ID: folderID, Name: folderName, ParentID: ptr("fld_parent"), Type: "DOCUMENT", Visibility: "EVERYONE", UserID: 3, TeamID: 7, CreatedAt: "2026-11-01T00:00:00.000Z", UpdatedAt: "2026-11-02T00:00:00.000Z"}
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	want := v1alpha1.FolderObservation{ID: folderID, Name: "Invoices", Type: "DOCUMENT", Visibility: "ADMIN", Pinned: true, UserID: 3, TeamID: 7, CreatedAt: "2026-11-01T00:00:00.000Z", UpdatedAt: "2026-11-03T00:00:00.000Z"}
	if !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
}

func TestUpdateWithoutParentMovesFolderToRoot(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{contractsJSON}}
	cr := newFolder(folderID, v1alpha1.FolderParameters{Name: folderName, Type: ptr("DOCUMENT"), Visibility: ptr("EVERYONE"), Pinned: ptr(false)})
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/folder/update",
		Body: map[string]any{
			"folderId": folderID,
			"data":     map[string]any{"name": folderName, "parentId": nil, "visibility": "EVERYONE", "pinned": false},
		},
	})
}

func TestUpdateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), newFolder(folderID, v1alpha1.FolderParameters{Name: folderName}))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsFolderID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newFolder(folderID, v1alpha1.FolderParameters{Name: folderName})); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: "/api/v2/folder/delete", Body: map[string]any{"folderId": folderID}})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{`{"message":"Folder not found"}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newFolder(folderID, v1alpha1.FolderParameters{Name: folderName})); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Delete(t.Context(), newFolder(folderID, v1alpha1.FolderParameters{Name: folderName}))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}
