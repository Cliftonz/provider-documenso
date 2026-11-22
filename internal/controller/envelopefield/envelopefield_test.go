// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopefield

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

	"github.com/Cliftonz/provider-documenso/apis/envelopefield/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

const (
	envelopeID    = "envelope_abmxaesukiwyfeoh"
	itemID        = "envelope_item_wvkcitrihaccstom"
	fieldID       = 2
	textJSON      = `{"envelopeId":"envelope_abmxaesukiwyfeoh","envelopeItemId":"envelope_item_wvkcitrihaccstom","type":"TEXT","id":2,"secondaryId":"cmwqsshuz0006t12s0y1v190m","recipientId":1,"page":1,"positionX":"12.345","positionY":"30","width":"25","height":"4","customText":"","inserted":false,"fieldMeta":{"label":"Company","placeholder":"","required":false,"readOnly":false,"fontSize":12,"type":"text","text":"","textAlign":"left"}}`
	createdJSON   = `{"data":[{"envelopeId":"envelope_abmxaesukiwyfeoh","envelopeItemId":"envelope_item_wvkcitrihaccstom","type":"TEXT","id":2,"secondaryId":"cmwqsshuz0006t12s0y1v190m","recipientId":1,"page":1,"positionX":"12.345","positionY":"30","width":"25","height":"4","customText":"","inserted":false,"fieldMeta":{"label":"Company","required":true,"type":"text"},"documentId":null,"templateId":1}]}`
	updatedJSON   = `{"data":[{"envelopeId":"envelope_abmxaesukiwyfeoh","envelopeItemId":"envelope_item_wvkcitrihaccstom","type":"TEXT","id":2,"secondaryId":"cmwqsshuz0006t12s0y1v190m","recipientId":1,"page":1,"positionX":"20","positionY":"31.5","width":"25","height":"4","customText":"","inserted":false,"fieldMeta":{"label":"Renamed","type":"text"},"documentId":null,"templateId":1}]}`
	notFoundJSON  = `{"message":"Field not found","code":"INTERNAL_SERVER_ERROR","data":{"code":"NOT_FOUND","httpStatus":404}}`
	serverErrJSON = `{"message":"boom"}`
	typeKey       = "type"
	textType      = "TEXT"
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

func newField(externalName string, fp v1alpha1.EnvelopeFieldParameters) *v1alpha1.EnvelopeField {
	cr := &v1alpha1.EnvelopeField{Spec: v1alpha1.EnvelopeFieldSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func observed(fp v1alpha1.EnvelopeFieldParameters) *v1alpha1.EnvelopeField {
	cr := newField("2", fp)
	cr.Status.AtProvider.ID = fieldID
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

func minimalSpec() v1alpha1.EnvelopeFieldParameters {
	return v1alpha1.EnvelopeFieldParameters{
		EnvelopeID:  envelopeID,
		RecipientID: "1",
		Type:        textType,
		Page:        1,
		PositionX:   12.345,
		PositionY:   30,
		Width:       25,
		Height:      4,
		FieldMeta:   &v1alpha1.FieldMeta{Label: ptr("Company")},
	}
}

func fullSpec() v1alpha1.EnvelopeFieldParameters {
	fp := minimalSpec()
	fp.EnvelopeItemID = itemID
	fp.FieldMeta = &v1alpha1.FieldMeta{
		Label:       ptr("Company"),
		Placeholder: ptr(""),
		Required:    ptr(false),
		ReadOnly:    ptr(false),
		FontSize:    ptr(12.0),
		Text:        ptr(""),
		TextAlign:   ptr("left"),
	}
	return fp
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), newField("", minimalSpec()))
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
	_, err := connectTo(t, api).Observe(t.Context(), newField("signature", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), `"signature"`) {
		t.Errorf("error = %v, want an error naming the invalid external name", err)
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{notFoundJSON}}
	got, err := connectTo(t, api).Observe(t.Context(), newField("2", minimalSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: "/api/v2/envelope/field/2"})
}

func TestObserveRequestsTheExactIDBeyondFloat32Precision(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{notFoundJSON}}
	if _, err := connectTo(t, api).Observe(t.Context(), newField("16777217", minimalSpec())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: "/api/v2/envelope/field/16777217"})
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{serverErrJSON}}
	_, err := connectTo(t, api).Observe(t.Context(), newField("2", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveExistingFieldLateInitializesItemAndMetaDefaults(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{textJSON}}
	cr := newField("2", minimalSpec())
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true, ResourceLateInitialized: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(cr.Spec.ForProvider, fullSpec()) {
		t.Errorf("forProvider\n got: %s\nwant: %s", encode(t, cr.Spec.ForProvider), encode(t, fullSpec()))
	}
	wantAt := v1alpha1.EnvelopeFieldObservation{
		ID:             fieldID,
		EnvelopeID:     envelopeID,
		EnvelopeItemID: itemID,
		RecipientID:    1,
		Type:           textType,
		SecondaryID:    "cmwqsshuz0006t12s0y1v190m",
		Page:           1,
		PositionX:      12.345,
		PositionY:      30,
		Width:          25,
		Height:         4,
		FieldMeta:      fullSpec().FieldMeta,
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, wantAt) {
		t.Errorf("atProvider\n got: %s\nwant: %s", encode(t, cr.Status.AtProvider), encode(t, wantAt))
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
}

func TestObserveUpToDateComparesManagedFields(t *testing.T) {
	with := func(edit func(*v1alpha1.EnvelopeFieldParameters)) v1alpha1.EnvelopeFieldParameters {
		fp := minimalSpec()
		edit(&fp)
		return fp
	}
	cases := map[string]struct {
		spec v1alpha1.EnvelopeFieldParameters
		want bool
	}{
		"MatchingWithServerDefaults": {spec: minimalSpec(), want: true},
		"MatchingFullySpecified":     {spec: fullSpec(), want: true},
		"MatchingWithRefs": {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) {
			fp.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
			fp.RecipientIDRef = &xpv2.NamespacedReference{Name: "signer"}
			fp.EnvelopeItemIDRef = &xpv2.NamespacedReference{Name: "nda"}
		}), want: true},
		"MetaUnsetAdoptsRemote":  {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.FieldMeta = nil }), want: true},
		"PageDiffers":            {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.Page = 2 }), want: false},
		"PositionXDiffers":       {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.PositionX = 20 }), want: false},
		"PositionYDiffers":       {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.PositionY = 31.5 }), want: false},
		"WidthDiffers":           {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.Width = 26 }), want: false},
		"HeightDiffers":          {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.Height = 5 }), want: false},
		"LabelDiffers":           {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.FieldMeta.Label = ptr("Renamed") }), want: false},
		"MetaPropMissingRemote":  {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.FieldMeta.CharacterLimit = ptr(40.0) }), want: false},
		"EnvelopeItemIDDiffers":  {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.EnvelopeItemID = "envelope_item_other" }), want: false},
		"RecipientIsNotCompared": {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.RecipientID = "9" }), want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{status: http.StatusOK, responses: []string{textJSON}}
			got, err := connectTo(t, api).Observe(t.Context(), newField("2", tc.spec))
			if err != nil {
				t.Fatal(err)
			}
			if got.ResourceUpToDate != tc.want {
				t.Errorf("ResourceUpToDate = %v, want %v", got.ResourceUpToDate, tc.want)
			}
		})
	}
}

func TestCreatePostsOneFieldWithDerivedMetaTypeAndSetsExternalName(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{createdJSON}}
	fp := minimalSpec()
	fp.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
	fp.EnvelopeItemID = itemID
	fp.FieldMeta.Required = ptr(true)
	cr := newField("", fp)
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != "2" {
		t.Errorf("external-name = %q, want %q", got, "2")
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/field/create-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data": []any{map[string]any{
				typeKey:          textType,
				"fieldMeta":      map[string]any{typeKey: "text", "label": "Company", "required": true},
				"recipientId":    float64(1),
				"envelopeItemId": itemID,
				"page":           float64(1),
				"positionX":      12.345,
				"positionY":      float64(30),
				"width":          float64(25),
				"height":         float64(4),
			}},
		},
	})
}

func TestCreateWithoutMetaOrItemOmitsThem(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{createdJSON}}
	fp := minimalSpec()
	fp.Type = "SIGNATURE"
	fp.FieldMeta = nil
	if _, err := connectTo(t, api).Create(t.Context(), newField("", fp)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/field/create-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data": []any{map[string]any{
				typeKey:       "SIGNATURE",
				"recipientId": float64(1),
				"page":        float64(1),
				"positionX":   12.345,
				"positionY":   float64(30),
				"width":       float64(25),
				"height":      float64(4),
			}},
		},
	})
}

func TestCreateNonNumericRecipientIDIsAnError(t *testing.T) {
	api := &fakeAPI{}
	fp := minimalSpec()
	fp.RecipientID = "signer"
	_, err := connectTo(t, api).Create(t.Context(), newField("", fp))
	if err == nil || !strings.Contains(err.Error(), `"signer"`) {
		t.Errorf("error = %v, want an error naming the invalid recipient id", err)
	}
	assertReceived(t, api)
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"Input validation failed"}`}}
	_, err := connectTo(t, api).Create(t.Context(), newField("", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestUpdatePostsPlacementAndMetaWithoutRecipient(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	fp := fullSpec()
	fp.PositionX, fp.PositionY = 20, 31.5
	fp.FieldMeta.Label = ptr("Renamed")
	if _, err := connectTo(t, api).Update(t.Context(), observed(fp)); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/field/update-many",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data": []any{map[string]any{
				"id":    float64(fieldID),
				typeKey: textType,
				"fieldMeta": map[string]any{
					typeKey:       "text",
					"label":       "Renamed",
					"placeholder": "",
					"required":    false,
					"readOnly":    false,
					"fontSize":    float64(12),
					"text":        "",
					"textAlign":   "left",
				},
				"envelopeItemId": itemID,
				"page":           float64(1),
				"positionX":      float64(20),
				"positionY":      31.5,
				"width":          float64(25),
				"height":         float64(4),
			}},
		},
	})
}

func TestUpdateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), observed(fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsFieldID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(fullSpec())); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: "/api/v2/envelope/field/delete", Body: map[string]any{"fieldId": float64(fieldID)}})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{notFoundJSON}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(fullSpec())); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{serverErrJSON}}
	_, err := connectTo(t, api).Delete(t.Context(), observed(fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func encode(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUpdateReflectsTheResponseInStatus(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	fp := fullSpec()
	fp.PositionX, fp.PositionY = 20, 31.5
	fp.FieldMeta.Label = ptr("Renamed")
	cr := observed(fp)
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	want := v1alpha1.EnvelopeFieldObservation{
		ID:             fieldID,
		EnvelopeID:     envelopeID,
		EnvelopeItemID: itemID,
		RecipientID:    1,
		Type:           textType,
		SecondaryID:    "cmwqsshuz0006t12s0y1v190m",
		Page:           1,
		PositionX:      20,
		PositionY:      31.5,
		Width:          25,
		Height:         4,
		FieldMeta:      &v1alpha1.FieldMeta{Label: ptr("Renamed")},
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider\n got: %s\nwant: %s", encode(t, cr.Status.AtProvider), encode(t, want))
	}
}
