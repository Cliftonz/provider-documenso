// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopeitem

import (
	"net/http"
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
	"github.com/Cliftonz/provider-documenso/internal/testkit"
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

func connectTo(t *testing.T, api *testkit.Server, secrets ...*corev1.Secret) *external {
	t.Helper()
	b := kfake.NewClientBuilder()
	for _, s := range secrets {
		b = b.WithObjects(s)
	}
	return newExternal(b.Build())(testkit.Connect(t, api)).(*external)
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

func assertDoesNotExist(t *testing.T, got managed.ExternalObservation, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
}

var getEnvelope = testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &testkit.Server{}
	got, err := connectTo(t, api).Observe(t.Context(), newItem("", nil, nil))
	assertDoesNotExist(t, got, err)
	testkit.AssertReceived(t, api)
}

func TestObserveEnvelopeNotFoundDoesNotExist(t *testing.T) {
	api := &testkit.Server{Status: http.StatusNotFound, Responses: []string{`{"message":"Envelope could not be found"}`}}
	got, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, nil, nil))
	assertDoesNotExist(t, got, err)
	testkit.AssertReceived(t, api, getEnvelope)
}

func TestObserveItemMissingFromEnvelopeDoesNotExist(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{envelopeJSON}}
	got, err := connectTo(t, api).Observe(t.Context(), newItem("envelope_item_gone", nil, nil))
	assertDoesNotExist(t, got, err)
	testkit.AssertReceived(t, api, getEnvelope)
}

var (
	deletedEnvelopeJSON   = strings.Replace(envelopeJSON, `"deletedAt":null`, `"deletedAt":"2026-11-21T18:00:00.000Z","completedAt":"2026-11-21T17:00:00.000Z"`, 1)
	completedEnvelopeJSON = strings.Replace(envelopeJSON, `"deletedAt":null`, `"deletedAt":null,"completedAt":"2026-11-21T17:00:00.000Z"`, 1)
)

func deleting(cr *v1alpha1.EnvelopeItem) *v1alpha1.EnvelopeItem {
	now := metav1.Now()
	cr.SetDeletionTimestamp(&now)
	return cr
}

func TestObserveDeletingItemOfFrozenEnvelopeDoesNotExist(t *testing.T) {
	cases := map[string]string{"Completed": completedEnvelopeJSON, "Deleted": deletedEnvelopeJSON}
	for name, envelope := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{envelope}}
			got, err := connectTo(t, api).Observe(t.Context(), deleting(newItem(itemID, testkit.Ptr(itemTitle), nil)))
			assertDoesNotExist(t, got, err)
			testkit.AssertReceived(t, api, getEnvelope)
		})
	}
}

func TestObserveItemOfDeletedEnvelopeIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{deletedEnvelopeJSON}}
	_, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, testkit.Ptr(itemTitle), nil))
	if err == nil || !strings.Contains(err.Error(), `envelope "`+envelopeID+`" is deleted`) {
		t.Errorf("error = %v, want envelope %q is deleted", err, envelopeID)
	}
}

func TestObserveItemOfCompletedEnvelopeExists(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{completedEnvelopeJSON}}
	got, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, testkit.Ptr(itemTitle), nil))
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusInternalServerError, Responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, nil, nil))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveExistingItemLateInitializesOnlyTitle(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{envelopeJSON}}
	cr := newItem(itemID, nil, nil)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if fp := cr.Spec.ForProvider; !reflect.DeepEqual(fp.Title, testkit.Ptr(itemTitle)) || fp.Order != nil {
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
		"Matching":                {title: itemTitle, order: testkit.Ptr(2), want: true},
		"TitleDiffers":            {title: "Renamed", order: testkit.Ptr(2), want: false},
		"OrderDiffers":            {title: itemTitle, order: testkit.Ptr(1), want: false},
		"OrderUnsetIgnoresRemote": {title: itemTitle, order: nil, want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{envelopeJSON}}
			got, err := connectTo(t, api).Observe(t.Context(), newItem(itemID, testkit.Ptr(tc.title), tc.order))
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
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"data":[{"id":"` + itemID + `"}]}`}}
	cr := newItem("", nil, nil)
	if _, err := connectTo(t, api, pdfSecret()).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != itemID {
		t.Errorf("external-name = %q, want %q", got, itemID)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method:     http.MethodPost,
		Path:       "/api/v2/envelope/item/create-many",
		FormFields: []string{"payload", "files"},
		Body:       map[string]any{"envelopeId": envelopeID},
		Files:      []testkit.File{{Field: "files", Filename: "nda.pdf", ContentType: "application/pdf", Data: pdf}},
	})
}

func TestCreateWithoutSecretIsAnError(t *testing.T) {
	api := &testkit.Server{}
	_, err := connectTo(t, api).Create(t.Context(), newItem("", nil, nil))
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("error = %v, want the Secret not to be found", err)
	}
	testkit.AssertReceived(t, api)
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"Invalid file type"}`}}
	_, err := connectTo(t, api, pdfSecret()).Create(t.Context(), newItem("", nil, nil))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestUpdatePostsTitleAndOrder(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	if _, err := connectTo(t, api).Update(t.Context(), newItem(itemID, testkit.Ptr("Renamed"), testkit.Ptr(3))); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/item/update-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data":       []any{map[string]any{"envelopeItemId": itemID, "title": "Renamed", "order": float64(3)}},
		},
	})
}

func TestUpdateWithoutOrderOmitsIt(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	if _, err := connectTo(t, api).Update(t.Context(), newItem(itemID, testkit.Ptr("Renamed"), nil)); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/item/update-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data":       []any{map[string]any{"envelopeItemId": itemID, "title": "Renamed"}},
		},
	})
}

func TestUpdateRefreshesObservedTitleAndOrder(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	cr := newItem(itemID, testkit.Ptr("Renamed"), testkit.Ptr(3))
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
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), newItem(itemID, testkit.Ptr("Renamed"), testkit.Ptr(3)))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsEnvelopeAndItemID(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newItem(itemID, nil, nil)); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/item/delete",
		Body:   map[string]any{"envelopeId": envelopeID, "envelopeItemId": itemID},
	})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &testkit.Server{Status: http.StatusNotFound, Responses: []string{`{"message":"Envelope item not found"}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newItem(itemID, nil, nil)); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusInternalServerError, Responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Delete(t.Context(), newItem(itemID, nil, nil))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}
