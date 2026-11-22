// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopeattachment

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/envelopeattachment/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

const (
	attachmentID = "att_1"
	envelopeID   = "envelope_1"
	label        = "Terms"
	termsURL     = "https://example.com/terms"
	listQuery    = "envelopeId=envelope_1"
	termsJSON    = `{"id":"att_1","type":"link","label":"Terms","data":"https://example.com/terms"}`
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
		if _, err := io.WriteString(w, api.responses[len(api.received)-1]); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	c, err := documenso.NewClientWithResponses(srv.URL + "/api/v2")
	if err != nil {
		t.Fatal(err)
	}
	return &external{client: c}
}

func list(attachments ...string) string {
	return `{"data":[` + strings.Join(attachments, ",") + `]}`
}

func params() v1alpha1.EnvelopeAttachmentParameters {
	return v1alpha1.EnvelopeAttachmentParameters{EnvelopeID: envelopeID, Label: label, URL: termsURL}
}

func newAttachment(externalName string, fp v1alpha1.EnvelopeAttachmentParameters) *v1alpha1.EnvelopeAttachment {
	cr := &v1alpha1.EnvelopeAttachment{Spec: v1alpha1.EnvelopeAttachmentSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), newAttachment("", params()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNotInListDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{list(strings.Replace(termsJSON, attachmentID, "att_other", 1))}}
	got, err := connectTo(t, api).Observe(t.Context(), newAttachment(attachmentID, params()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: "/api/v2/envelope/attachment", Query: listQuery})
}

func TestObserveListNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{`{"message":"Envelope not found"}`}}
	got, err := connectTo(t, api).Observe(t.Context(), newAttachment(attachmentID, params()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
}

func TestObserveListServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Observe(t.Context(), newAttachment(attachmentID, params()))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveExistingAttachment(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{list(strings.Replace(termsJSON, attachmentID, "att_other", 1), termsJSON)}}
	cr := newAttachment(attachmentID, params())
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	wantAt := v1alpha1.EnvelopeAttachmentObservation{ID: attachmentID, EnvelopeID: envelopeID, Type: "link", Label: label, URL: termsURL}
	if !reflect.DeepEqual(cr.Status.AtProvider, wantAt) {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, wantAt)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
}

func TestObserveUpToDateComparesLabelAndURL(t *testing.T) {
	with := func(edit func(*v1alpha1.EnvelopeAttachmentParameters)) v1alpha1.EnvelopeAttachmentParameters {
		fp := params()
		edit(&fp)
		return fp
	}
	cases := map[string]struct {
		spec v1alpha1.EnvelopeAttachmentParameters
		want bool
	}{
		"Matching":     {spec: params(), want: true},
		"LabelDiffers": {spec: with(func(fp *v1alpha1.EnvelopeAttachmentParameters) { fp.Label = "Privacy" }), want: false},
		"URLDiffers":   {spec: with(func(fp *v1alpha1.EnvelopeAttachmentParameters) { fp.URL = "https://example.com/privacy" }), want: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{status: http.StatusOK, responses: []string{list(termsJSON)}}
			got, err := connectTo(t, api).Observe(t.Context(), newAttachment(attachmentID, tc.spec))
			if err != nil {
				t.Fatal(err)
			}
			if got.ResourceUpToDate != tc.want {
				t.Errorf("ResourceUpToDate = %v, want %v", got.ResourceUpToDate, tc.want)
			}
		})
	}
}

func TestCreatePostsAttachmentAndSetsExternalName(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"id":"att_1"}`}}
	cr := newAttachment("", params())
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != attachmentID {
		t.Errorf("external-name = %q, want %q", got, attachmentID)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/attachment/create",
		Body:   map[string]any{"envelopeId": envelopeID, "data": map[string]any{"label": label, "data": termsURL}},
	})
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Create(t.Context(), newAttachment("", params()))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestUpdatePostsLabelAndURL(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Update(t.Context(), newAttachment(attachmentID, params())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/attachment/update",
		Body:   map[string]any{"id": attachmentID, "data": map[string]any{"label": label, "data": termsURL}},
	})
}

func TestUpdateReflectsSentValuesInStatus(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"success":true}`}}
	cr := newAttachment(attachmentID, params())
	cr.Status.AtProvider = v1alpha1.EnvelopeAttachmentObservation{ID: attachmentID, Label: "stale", URL: "https://example.com/stale"}
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := cr.Status.AtProvider; got.Label != label || got.URL != termsURL {
		t.Errorf("atProvider label, url = %q, %q, want %q, %q", got.Label, got.URL, label, termsURL)
	}
}

func TestUpdateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), newAttachment(attachmentID, params()))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsAttachmentID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newAttachment(attachmentID, params())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: "/api/v2/envelope/attachment/delete", Body: map[string]any{"id": attachmentID}})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{`{"message":"Attachment not found"}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newAttachment(attachmentID, params())); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Delete(t.Context(), newAttachment(attachmentID, params()))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}
