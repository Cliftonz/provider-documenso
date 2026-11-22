// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopeitem

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/Cliftonz/provider-documenso/apis/envelopeitem/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

const (
	envelopeID   = "envelope_ctyebzxbbibooztr"
	itemID       = "envelope_item_qxxcxvhpqsfvdtqo"
	updatedJSON  = `{"data":[{"id":"envelope_item_qxxcxvhpqsfvdtqo","order":3,"title":"Renamed","envelopeId":"envelope_ctyebzxbbibooztr"}]}`
	envelopeJSON = `{"deletedAt":null,"envelopeItems":[{"id":"envelope_item_other"},` +
		`{"id":"envelope_item_qxxcxvhpqsfvdtqo","title":"nda","envelopeId":"envelope_ctyebzxbbibooztr","order":2,"documentDataId":"cmwqo3rfd0009pz2s"}]}`
	itemTitle = "nda"
)

var pdf = []byte("%PDF-1.1\n%\xe2\xe3\xcf\xd3\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n")

type file struct {
	Field       string
	Filename    string
	ContentType string
	Data        []byte
}

type request struct {
	Method string
	Path   string
	Body   map[string]any
	Files  []file
}

type fakeAPI struct {
	status    int
	responses []string
	received  []request
}

func connectTo(t *testing.T, api *fakeAPI, secrets ...*corev1.Secret) *external {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := request{Method: r.Method, Path: r.URL.Path}
		raw := readBody(t, r.Body)
		if ct := r.Header.Get("Content-Type"); strings.HasPrefix(ct, "multipart/") {
			raw = readParts(t, ct, raw, &got)
		}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &got.Body); err != nil {
				t.Error(err)
			}
		}
		api.received = append(api.received, got)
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
	b := kfake.NewClientBuilder()
	for _, s := range secrets {
		b = b.WithObjects(s)
	}
	return newExternal(b.Build())(c).(*external)
}

func readParts(t *testing.T, contentType string, raw []byte, got *request) []byte {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		t.Error(err)
	}
	var payload []byte
	parts := multipart.NewReader(bytes.NewReader(raw), params["boundary"])
	for {
		p, err := parts.NextPart()
		if err == io.EOF {
			return payload
		}
		if err != nil {
			t.Error(err)
			return payload
		}
		if p.FormName() == "payload" {
			payload = readBody(t, p)
			continue
		}
		got.Files = append(got.Files, file{Field: p.FormName(), Filename: p.FileName(), ContentType: p.Header.Get("Content-Type"), Data: readBody(t, p)})
	}
}

func readBody(t *testing.T, r io.Reader) []byte {
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Error(err)
	}
	return raw
}

func ptr[T any](v T) *T {
	return &v
}

func pdfSecret() *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "nda-pdf", Namespace: "team-a"}, Data: map[string][]byte{"nda.pdf": pdf}}
}

func newItem(externalName string, title *string, order *int) *v1alpha1.EnvelopeItem {
	cr := &v1alpha1.EnvelopeItem{
		ObjectMeta: metav1.ObjectMeta{Name: itemTitle, Namespace: "team-a"},
		Spec: v1alpha1.EnvelopeItemSpec{ForProvider: v1alpha1.EnvelopeItemParameters{
			EnvelopeID:    envelopeID,
			FileSecretRef: xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: "nda-pdf"}, Key: "nda.pdf"},
			Title:         title,
			Order:         order,
		}},
	}
	meta.SetExternalName(cr, externalName)
	return cr
}

func assertReceived(t *testing.T, api *fakeAPI, want ...request) {
	t.Helper()
	if !reflect.DeepEqual(api.received, want) {
		t.Errorf("received requests\n got: %#v\nwant: %#v", api.received, want)
	}
}

func assertDoesNotExist(t *testing.T, got managed.ExternalObservation, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
}

var getEnvelope = request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), newItem("", nil, nil))
	assertDoesNotExist(t, got, err)
	assertReceived(t, api)
}

func TestObserveEnvelopeNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{`{"message":"Envelope could not be found"}`}}
	got, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, nil, nil))
	assertDoesNotExist(t, got, err)
	assertReceived(t, api, getEnvelope)
}

func TestObserveItemMissingFromEnvelopeDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{envelopeJSON}}
	got, err := connectTo(t, api).Observe(t.Context(), newItem("envelope_item_gone", nil, nil))
	assertDoesNotExist(t, got, err)
	assertReceived(t, api, getEnvelope)
}

func TestObserveSoftDeletedEnvelopeDoesNotExist(t *testing.T) {
	deleted := strings.Replace(envelopeJSON, `"deletedAt":null`, `"deletedAt":"2026-11-21T18:00:00.000Z"`, 1)
	api := &fakeAPI{status: http.StatusOK, responses: []string{deleted}}
	got, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, nil, nil))
	assertDoesNotExist(t, got, err)
	assertReceived(t, api, getEnvelope)
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, nil, nil))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveExistingItemLateInitializesOnlyTitle(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{envelopeJSON}}
	cr := newItem(itemID, nil, nil)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if fp := cr.Spec.ForProvider; !reflect.DeepEqual(fp.Title, ptr(itemTitle)) || fp.Order != nil {
		t.Errorf("title, order = %v, %v, want nda, nil", fp.Title, fp.Order)
	}
	wantAt := v1alpha1.EnvelopeItemObservation{ID: itemID, EnvelopeID: envelopeID, Title: itemTitle, Order: 2, DocumentDataID: "cmwqo3rfd0009pz2s"}
	if cr.Status.AtProvider != wantAt {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, wantAt)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
}

func TestObserveUpToDateComparesTitleAndOrder(t *testing.T) {
	cases := map[string]struct {
		title string
		order *int
		want  bool
	}{
		"Matching":                {title: itemTitle, order: ptr(2), want: true},
		"TitleDiffers":            {title: "Renamed", order: ptr(2), want: false},
		"OrderDiffers":            {title: itemTitle, order: ptr(1), want: false},
		"OrderUnsetIgnoresRemote": {title: itemTitle, order: nil, want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{status: http.StatusOK, responses: []string{envelopeJSON}}
			got, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, ptr(tc.title), tc.order))
			if err != nil {
				t.Fatal(err)
			}
			want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: tc.want}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("observation = %+v, want %+v", got, want)
			}
		})
	}
}

func TestCreateUploadsSecretPDFAndSetsExternalName(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"data":[{"id":"` + itemID + `"}]}`}}
	cr := newItem("", nil, nil)
	if _, err := connectTo(t, api, pdfSecret()).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != itemID {
		t.Errorf("external-name = %q, want %q", got, itemID)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/item/create-many",
		Body:   map[string]any{"envelopeId": envelopeID},
		Files:  []file{{Field: "files", Filename: "nda.pdf", ContentType: "application/pdf", Data: pdf}},
	})
}

func TestCreateWithoutSecretIsAnError(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Create(t.Context(), newItem("", nil, nil))
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %v, want the Secret not to be found", err)
	}
	assertReceived(t, api)
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"Invalid file type"}`}}
	_, err := connectTo(t, api, pdfSecret()).Create(t.Context(), newItem("", nil, nil))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestUpdatePostsTitleAndOrder(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	if _, err := connectTo(t, api).Update(t.Context(), newItem(itemID, ptr("Renamed"), ptr(3))); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/item/update-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data":       []any{map[string]any{"envelopeItemId": itemID, "title": "Renamed", "order": float64(3)}},
		},
	})
}

func TestUpdateWithoutOrderOmitsIt(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	if _, err := connectTo(t, api).Update(t.Context(), newItem(itemID, ptr("Renamed"), nil)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/item/update-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data":       []any{map[string]any{"envelopeItemId": itemID, "title": "Renamed"}},
		},
	})
}

func TestUpdateRefreshesObservedTitleAndOrder(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	cr := newItem(itemID, ptr("Renamed"), ptr(3))
	cr.Status.AtProvider = v1alpha1.EnvelopeItemObservation{ID: itemID, EnvelopeID: envelopeID, Title: itemTitle, Order: 2, DocumentDataID: "cmwqo3rfd0009pz2s"}
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	want := v1alpha1.EnvelopeItemObservation{ID: itemID, EnvelopeID: envelopeID, Title: "Renamed", Order: 3, DocumentDataID: "cmwqo3rfd0009pz2s"}
	if cr.Status.AtProvider != want {
		t.Errorf("atProvider = %+v, want %+v", cr.Status.AtProvider, want)
	}
}

func TestUpdateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), newItem(itemID, ptr("Renamed"), ptr(3)))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsEnvelopeAndItemID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newItem(itemID, nil, nil)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/item/delete",
		Body:   map[string]any{"envelopeId": envelopeID, "envelopeItemId": itemID},
	})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{`{"message":"Envelope item not found"}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newItem(itemID, nil, nil)); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Delete(t.Context(), newItem(itemID, nil, nil))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}
