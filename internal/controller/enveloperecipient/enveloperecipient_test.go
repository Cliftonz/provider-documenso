// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package enveloperecipient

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

	"github.com/Cliftonz/provider-documenso/apis/enveloperecipient/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

const (
	envelopeID    = "envelope_yonvvlkxmofouary"
	recipientID   = 3
	signerJSON    = `{"envelopeId":"envelope_yonvvlkxmofouary","role":"APPROVER","readStatus":"NOT_OPENED","signingStatus":"NOT_SIGNED","sendStatus":"NOT_SENT","id":3,"email":"signer@example.com","name":"Signer","token":"1qSNgWP8Ku4uU8CxEXsbM","documentDeletedAt":null,"expired":null,"expiresAt":null,"expirationNotifiedAt":null,"signedAt":null,"authOptions":{"accessAuth":["ACCOUNT"],"actionAuth":[]},"signingOrder":5,"rejectionReason":null,"fields":[]}`
	createdJSON   = `{"data":[{"envelopeId":"envelope_yonvvlkxmofouary","role":"APPROVER","readStatus":"NOT_OPENED","signingStatus":"NOT_SIGNED","sendStatus":"NOT_SENT","id":3,"email":"signer@example.com","name":"Signer","token":"1qSNgWP8Ku4uU8CxEXsbM","documentDeletedAt":null,"expired":null,"expiresAt":null,"expirationNotifiedAt":null,"signedAt":null,"authOptions":{"accessAuth":["ACCOUNT"],"actionAuth":[]},"signingOrder":5,"rejectionReason":null}]}`
	updatedJSON   = `{"data":[{"envelopeId":"envelope_yonvvlkxmofouary","role":"APPROVER","readStatus":"NOT_OPENED","signingStatus":"NOT_SIGNED","sendStatus":"NOT_SENT","id":3,"email":"signer@example.com","name":"Renamed","token":"1qSNgWP8Ku4uU8CxEXsbM","documentDeletedAt":null,"expired":null,"expiresAt":null,"expirationNotifiedAt":null,"signedAt":null,"authOptions":{"accessAuth":[],"actionAuth":[]},"signingOrder":5,"rejectionReason":null,"documentId":null,"templateId":2}]}`
	notFoundJSON  = `{"message":"Recipient not found","code":"INTERNAL_SERVER_ERROR","data":{"code":"NOT_FOUND","httpStatus":404}}`
	serverErrJSON = `{"message":"boom"}`
	signerEmail   = "signer@example.com"
	signerName    = "Signer"
	approverRole  = "APPROVER"
	accountAuth   = "ACCOUNT"
)

type request struct {
	Method string
	Path   string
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
		got := request{Method: r.Method, Path: r.URL.Path}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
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
	return &external{client: c}
}

func newRecipient(externalName string, fp v1alpha1.EnvelopeRecipientParameters) *v1alpha1.EnvelopeRecipient {
	cr := &v1alpha1.EnvelopeRecipient{Spec: v1alpha1.EnvelopeRecipientSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func observed(fp v1alpha1.EnvelopeRecipientParameters) *v1alpha1.EnvelopeRecipient {
	cr := newRecipient("3", fp)
	cr.Status.AtProvider.ID = recipientID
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

func signerSpec() v1alpha1.EnvelopeRecipientParameters {
	return v1alpha1.EnvelopeRecipientParameters{
		EnvelopeID:   envelopeID,
		Email:        signerEmail,
		Name:         signerName,
		Role:         approverRole,
		SigningOrder: ptr(5),
		AccessAuth:   []string{accountAuth},
	}
}

func minimalSpec() v1alpha1.EnvelopeRecipientParameters {
	return v1alpha1.EnvelopeRecipientParameters{EnvelopeID: envelopeID, Email: signerEmail, Name: signerName, Role: approverRole}
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), newRecipient("", minimalSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNonNumericExternalNameIsAnError(t *testing.T) {
	api := &fakeAPI{}
	_, err := connectTo(t, api).Observe(t.Context(), newRecipient("signer", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), `"signer"`) {
		t.Errorf("error = %v, want an error naming the invalid external name", err)
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{notFoundJSON}}
	got, err := connectTo(t, api).Observe(t.Context(), newRecipient("3", minimalSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: "/api/v2/envelope/recipient/3"})
}

func TestObserveRequestsTheExactIDBeyondFloat32Precision(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{notFoundJSON}}
	if _, err := connectTo(t, api).Observe(t.Context(), newRecipient("16777217", minimalSpec())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: "/api/v2/envelope/recipient/16777217"})
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{serverErrJSON}}
	_, err := connectTo(t, api).Observe(t.Context(), newRecipient("3", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveExistingRecipientLateInitializesOrderAndAuth(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{signerJSON}}
	cr := newRecipient("3", minimalSpec())
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(cr.Spec.ForProvider, signerSpec()) {
		t.Errorf("forProvider\n got: %+v\nwant: %+v", cr.Spec.ForProvider, signerSpec())
	}
	wantAt := v1alpha1.EnvelopeRecipientObservation{
		ID:            recipientID,
		EnvelopeID:    envelopeID,
		Email:         signerEmail,
		Name:          signerName,
		Role:          approverRole,
		SigningOrder:  ptr(5),
		AccessAuth:    []string{accountAuth},
		ActionAuth:    []string{},
		ReadStatus:    "NOT_OPENED",
		SigningStatus: "NOT_SIGNED",
		SendStatus:    "NOT_SENT",
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, wantAt) {
		t.Errorf("atProvider\n got: %+v\nwant: %+v", cr.Status.AtProvider, wantAt)
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
}

func TestObserveKeepsEmptyAuthListsForClearing(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{signerJSON}}
	fp := signerSpec()
	fp.AccessAuth = []string{}
	cr := newRecipient("3", fp)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if got.ResourceUpToDate || got.ResourceLateInitialized {
		t.Errorf("observation = %+v, want neither up to date nor late-initialized so Update clears the remote accessAuth", got)
	}
	if l := cr.Spec.ForProvider.AccessAuth; len(l) != 0 {
		t.Errorf("accessAuth = %v, want it to stay empty", l)
	}
}

func TestObserveUpToDateComparesManagedFields(t *testing.T) {
	with := func(edit func(*v1alpha1.EnvelopeRecipientParameters)) v1alpha1.EnvelopeRecipientParameters {
		fp := signerSpec()
		edit(&fp)
		return fp
	}
	placeholder := strings.Replace(signerJSON, `"email":"signer@example.com"`, `"email":""`, 1)
	actionSet := strings.Replace(signerJSON, `"actionAuth":[]`, `"actionAuth":["PASSWORD"]`, 1)
	cases := map[string]struct {
		remote string
		spec   v1alpha1.EnvelopeRecipientParameters
		want   bool
	}{
		"Matching": {remote: signerJSON, spec: signerSpec(), want: true},
		"MatchingWithEnvelopeRef": {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) {
			fp.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
		}), want: true},
		"MatchingPlaceholderEmail":    {remote: placeholder, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.Email = "" }), want: true},
		"MatchingEmptyActionAuth":     {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.ActionAuth = []string{} }), want: true},
		"EmailDiffers":                {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.Email = "other@example.com" }), want: false},
		"PlaceholderButEmailRemote":   {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.Email = "" }), want: false},
		"NameDiffers":                 {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.Name = "Other" }), want: false},
		"RoleDiffers":                 {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.Role = "SIGNER" }), want: false},
		"SigningOrderDiffers":         {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.SigningOrder = ptr(1) }), want: false},
		"AccessAuthDiffers":           {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.AccessAuth = []string{"TWO_FACTOR_AUTH"} }), want: false},
		"AccessAuthEmptyButSetRemote": {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.AccessAuth = []string{} }), want: false},
		"ActionAuthSetButEmptyRemote": {remote: signerJSON, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.ActionAuth = []string{"PASSWORD"} }), want: false},
		"ActionAuthEmptyButSetRemote": {remote: actionSet, spec: with(func(fp *v1alpha1.EnvelopeRecipientParameters) { fp.ActionAuth = []string{} }), want: false},
		"ActionAuthUnsetAdoptsRemote": {remote: actionSet, spec: signerSpec(), want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{status: http.StatusOK, responses: []string{tc.remote}}
			got, err := connectTo(t, api).Observe(t.Context(), newRecipient("3", tc.spec))
			if err != nil {
				t.Fatal(err)
			}
			if got.ResourceUpToDate != tc.want {
				t.Errorf("ResourceUpToDate = %v, want %v", got.ResourceUpToDate, tc.want)
			}
		})
	}
}

func TestCreatePostsOneRecipientAndSetsExternalName(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{createdJSON}}
	fp := signerSpec()
	fp.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
	fp.ActionAuth = []string{"PASSWORD"}
	cr := newRecipient("", fp)
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != "3" {
		t.Errorf("external-name = %q, want %q", got, "3")
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/recipient/create-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data": []any{map[string]any{
				"email":        signerEmail,
				"name":         signerName,
				"role":         approverRole,
				"signingOrder": float64(5),
				"accessAuth":   []any{accountAuth},
				"actionAuth":   []any{"PASSWORD"},
			}},
		},
	})
}

func TestCreatePlaceholderSendsEmptyEmail(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{createdJSON}}
	fp := minimalSpec()
	fp.Email = ""
	if _, err := connectTo(t, api).Create(t.Context(), newRecipient("", fp)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/recipient/create-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data":       []any{map[string]any{"email": "", "name": signerName, "role": approverRole}},
		},
	})
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusUnauthorized, responses: []string{`{"message":"You do not have permission to set the action auth"}`}}
	_, err := connectTo(t, api).Create(t.Context(), newRecipient("", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("error = %v, want an error reporting HTTP 401", err)
	}
}

func TestUpdatePostsEveryMutableFieldWithEmptyAuthLists(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	fp := minimalSpec()
	fp.Name = "Renamed"
	fp.SigningOrder = ptr(5)
	if _, err := connectTo(t, api).Update(t.Context(), observed(fp)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/recipient/update-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data": []any{map[string]any{
				"id":           float64(recipientID),
				"email":        signerEmail,
				"name":         "Renamed",
				"role":         approverRole,
				"signingOrder": float64(5),
				"accessAuth":   []any{},
				"actionAuth":   []any{},
			}},
		},
	})
}

func TestUpdatePostsSetAuthLists(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	fp := minimalSpec()
	fp.AccessAuth = []string{accountAuth}
	fp.ActionAuth = []string{"PASSKEY"}
	if _, err := connectTo(t, api).Update(t.Context(), observed(fp)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/recipient/update-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data": []any{map[string]any{
				"id":         float64(recipientID),
				"email":      signerEmail,
				"name":       signerName,
				"role":       approverRole,
				"accessAuth": []any{accountAuth},
				"actionAuth": []any{"PASSKEY"},
			}},
		},
	})
}

func TestUpdateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), observed(minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsRecipientID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(minimalSpec())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: "/api/v2/envelope/recipient/delete", Body: map[string]any{"recipientId": float64(recipientID)}})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{`{"message":"Document not found"}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(minimalSpec())); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{serverErrJSON}}
	_, err := connectTo(t, api).Delete(t.Context(), observed(minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestUpdateRefreshesObservationFromResponse(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	cr := observed(minimalSpec())
	cr.Status.AtProvider.Name = "Signer"
	cr.Status.AtProvider.AccessAuth = []string{"ACCOUNT"}
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	want := v1alpha1.EnvelopeRecipientObservation{
		ID:            recipientID,
		EnvelopeID:    envelopeID,
		Email:         "signer@example.com",
		Name:          "Renamed",
		Role:          "APPROVER",
		SigningOrder:  ptr(5),
		AccessAuth:    []string{},
		ActionAuth:    []string{},
		ReadStatus:    "NOT_OPENED",
		SigningStatus: "NOT_SIGNED",
		SendStatus:    "NOT_SENT",
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider\n got: %+v\nwant: %+v", cr.Status.AtProvider, want)
	}
}
