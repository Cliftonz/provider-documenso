// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopefield

import (
	"cmp"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/envelopefield/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/testkit"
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

func connectTo(t *testing.T, api *testkit.Server) *external {
	t.Helper()
	return &external{client: testkit.Connect(t, api)}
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
		FieldMeta:   &v1alpha1.FieldMeta{Label: testkit.Ptr("Company")},
	}
}

func fullSpec() v1alpha1.EnvelopeFieldParameters {
	fp := minimalSpec()
	fp.EnvelopeItemID = itemID
	fp.FieldMeta = &v1alpha1.FieldMeta{
		Label:       testkit.Ptr("Company"),
		Placeholder: testkit.Ptr(""),
		Required:    testkit.Ptr(false),
		ReadOnly:    testkit.Ptr(false),
		FontSize:    testkit.Ptr(12.0),
		Text:        testkit.Ptr(""),
		TextAlign:   testkit.Ptr("left"),
	}
	return fp
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &testkit.Server{}
	got, err := connectTo(t, api).Observe(t.Context(), newField("", minimalSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	testkit.AssertReceived(t, api)
}

func TestObserveNonNumericExternalNameIsAnError(t *testing.T) {
	api := &testkit.Server{}
	_, err := connectTo(t, api).Observe(t.Context(), newField("signature", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), `"signature"`) {
		t.Errorf("error = %v, want an error naming the invalid external name", err)
	}
	testkit.AssertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &testkit.Server{Status: http.StatusNotFound, Responses: []string{notFoundJSON}}
	got, err := connectTo(t, api).Observe(t.Context(), newField("2", minimalSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/field/2"})
}

func TestObserveRequestsTheExactIDBeyondFloat32Precision(t *testing.T) {
	api := &testkit.Server{Status: http.StatusNotFound, Responses: []string{notFoundJSON}}
	if _, err := connectTo(t, api).Observe(t.Context(), newField("16777217", minimalSpec())); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/field/16777217"})
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusInternalServerError, Responses: []string{serverErrJSON}}
	_, err := connectTo(t, api).Observe(t.Context(), newField("2", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func deleting(fp v1alpha1.EnvelopeFieldParameters) *v1alpha1.EnvelopeField {
	cr := newField("2", fp)
	cr.SetDeletionTimestamp(&metav1.Time{Time: time.Now()})
	return cr
}

func TestObserveDeletingFieldOfDeletedEnvelopeDoesNotExist(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"envelope_abmxaesukiwyfeoh","completedAt":null,"deletedAt":"2026-12-01T00:00:00.000Z"}`}}
	got, err := connectTo(t, api).Observe(t.Context(), deleting(minimalSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID})
}

func TestObserveDeletingFieldOfOpenEnvelopeGetsTheField(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"envelope_abmxaesukiwyfeoh","completedAt":null,"deletedAt":null}`, textJSON}}
	got, err := connectTo(t, api).Observe(t.Context(), deleting(minimalSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceExists {
		t.Errorf("observation = %+v, want resource to exist", got)
	}
	testkit.AssertReceived(t, api,
		testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID},
		testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/field/2"},
	)
}

func TestObserveDeletingFieldEnvelopeLookupFailureIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusInternalServerError, Responses: []string{serverErrJSON}}
	_, err := connectTo(t, api).Observe(t.Context(), deleting(minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), envelopeID) {
		t.Errorf("error = %v, want an error naming envelope %s", err, envelopeID)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID})
}

func TestObserveExistingFieldLateInitializesItemAndMetaDefaults(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{textJSON}}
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
		t.Errorf("forProvider\n got: %s\nwant: %s", testkit.Encode(t, cr.Spec.ForProvider), testkit.Encode(t, fullSpec()))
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
		t.Errorf("atProvider\n got: %s\nwant: %s", testkit.Encode(t, cr.Status.AtProvider), testkit.Encode(t, wantAt))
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
	withoutMeta, _, _ := strings.Cut(textJSON, `,"fieldMeta"`)
	cases := map[string]struct {
		remote string
		spec   v1alpha1.EnvelopeFieldParameters
		want   bool
	}{
		"MatchingWithServerDefaults": {spec: minimalSpec(), want: true},
		"MatchingFullySpecified":     {spec: fullSpec(), want: true},
		"MatchingWithRefs": {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) {
			fp.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
			fp.RecipientIDRef = &xpv2.NamespacedReference{Name: "signer"}
			fp.EnvelopeItemIDRef = &xpv2.NamespacedReference{Name: "nda"}
		}), want: true},
		"MetaUnsetAdoptsRemote":          {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.FieldMeta = nil }), want: true},
		"PageDiffers":                    {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.Page = 2 }), want: false},
		"PositionXDiffers":               {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.PositionX = 20 }), want: false},
		"PositionYDiffers":               {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.PositionY = 31.5 }), want: false},
		"WidthDiffers":                   {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.Width = 26 }), want: false},
		"HeightDiffers":                  {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.Height = 5 }), want: false},
		"LabelDiffers":                   {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.FieldMeta.Label = testkit.Ptr("Renamed") }), want: false},
		"MetaPropMissingRemoteIsIgnored": {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.FieldMeta.CharacterLimit = testkit.Ptr(40.0) }), want: true},
		"MetaMissingRemote":              {remote: withoutMeta + "}", spec: minimalSpec(), want: true},
		"EnvelopeItemIDDiffers":          {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.EnvelopeItemID = "envelope_item_other" }), want: false},
		"RecipientIsNotCompared":         {spec: with(func(fp *v1alpha1.EnvelopeFieldParameters) { fp.RecipientID = "9" }), want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{cmp.Or(tc.remote, textJSON)}}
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
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{createdJSON}}
	fp := minimalSpec()
	fp.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
	fp.EnvelopeItemID = itemID
	fp.FieldMeta.Required = testkit.Ptr(true)
	cr := newField("", fp)
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != "2" {
		t.Errorf("external-name = %q, want %q", got, "2")
	}
	testkit.AssertReceived(t, api, testkit.Request{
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
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{createdJSON}}
	fp := minimalSpec()
	fp.Type = "SIGNATURE"
	fp.FieldMeta = nil
	if _, err := connectTo(t, api).Create(t.Context(), newField("", fp)); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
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
	api := &testkit.Server{}
	fp := minimalSpec()
	fp.RecipientID = "signer"
	_, err := connectTo(t, api).Create(t.Context(), newField("", fp))
	if err == nil || !strings.Contains(err.Error(), `"signer"`) {
		t.Errorf("error = %v, want an error naming the invalid recipient id", err)
	}
	testkit.AssertReceived(t, api)
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"Input validation failed"}`}}
	_, err := connectTo(t, api).Create(t.Context(), newField("", minimalSpec()))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestUpdatePostsPlacementAndMetaWithoutRecipient(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	fp := fullSpec()
	fp.PositionX, fp.PositionY = 20, 31.5
	fp.FieldMeta.Label = testkit.Ptr("Renamed")
	if _, err := connectTo(t, api).Update(t.Context(), observed(fp)); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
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
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), observed(fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsFieldID(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(fullSpec())); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodPost, Path: "/api/v2/envelope/field/delete", Body: map[string]any{"fieldId": float64(fieldID)}})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &testkit.Server{Status: http.StatusNotFound, Responses: []string{notFoundJSON}}
	if _, err := connectTo(t, api).Delete(t.Context(), observed(fullSpec())); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusInternalServerError, Responses: []string{serverErrJSON}}
	_, err := connectTo(t, api).Delete(t.Context(), observed(fullSpec()))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestUpdateReflectsTheResponseInStatus(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	fp := fullSpec()
	fp.PositionX, fp.PositionY = 20, 31.5
	fp.FieldMeta.Label = testkit.Ptr("Renamed")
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
		FieldMeta:      &v1alpha1.FieldMeta{Label: testkit.Ptr("Renamed")},
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, want) {
		t.Errorf("atProvider\n got: %s\nwant: %s", testkit.Encode(t, cr.Status.AtProvider), testkit.Encode(t, want))
	}
}

func TestObserveLateInitializesOnlyMetaPropsTheTypeAllows(t *testing.T) {
	remote := strings.Replace(textJSON, `"fieldMeta":{"label":"Company",`, `"fieldMeta":{"label":"Company","fontFamily":"handwriting",`, 1)
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{remote}}
	fp := minimalSpec()
	fp.FieldMeta = nil
	cr := newField("2", fp)
	if _, err := connectTo(t, api).Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	m := cr.Spec.ForProvider.FieldMeta
	if m == nil || m.Label == nil || *m.Label != "Company" || m.FontFamily != nil {
		t.Errorf("forProvider.fieldMeta = %s, want label Company and no fontFamily", testkit.Encode(t, m))
	}
}

func TestObserveIgnoresRemoteMetaPropsTheTypeDisallows(t *testing.T) {
	remote := strings.Replace(textJSON, `"fieldMeta":{"label":"Company",`, `"fieldMeta":{"label":"Company","fontFamily":"handwriting",`, 1)
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{remote}}
	got, err := connectTo(t, api).Observe(t.Context(), newField("2", fullSpec()))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceUpToDate {
		t.Error("ResourceUpToDate = false, want true when only a disallowed remote prop differs")
	}
}

func TestObserveLateInitializesOnlyValueKeysTheTypeAllows(t *testing.T) {
	remote := `{"envelopeId":"envelope_abmxaesukiwyfeoh","envelopeItemId":"envelope_item_wvkcitrihaccstom","type":"DROPDOWN","id":2,"secondaryId":"cmwqsshuz0006t12s0y1v190m","recipientId":1,"page":1,"positionX":"12.345","positionY":"30","width":"25","height":"4","customText":"","inserted":false,"fieldMeta":{"label":"Plan","type":"dropdown","defaultValue":"Option 1","values":[{"id":1,"checked":false,"value":"Option 1"}]}}`
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{remote}}
	fp := minimalSpec()
	fp.Type = "DROPDOWN"
	fp.FieldMeta = nil
	cr := newField("2", fp)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if !got.ResourceUpToDate {
		t.Error("ResourceUpToDate = false, want true")
	}
	want := &v1alpha1.FieldMeta{Label: testkit.Ptr("Plan"), DefaultValue: testkit.Ptr("Option 1"), Values: []v1alpha1.FieldMetaValue{{Value: "Option 1"}}}
	if !reflect.DeepEqual(cr.Spec.ForProvider.FieldMeta, want) {
		t.Errorf("forProvider.fieldMeta\n got: %s\nwant: %s", testkit.Encode(t, cr.Spec.ForProvider.FieldMeta), testkit.Encode(t, want))
	}
}

func TestObserveTreatsDroppedMetaPropsAsServerOwnedOnceApplied(t *testing.T) {
	cases := map[string]struct {
		applied int64
		want    bool
	}{
		"ChangedSpecNotYetApplied": {applied: 1, want: false},
		"ChangedSpecApplied":       {applied: 2, want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{textJSON}}
			fp := fullSpec()
			fp.FieldMeta.CharacterLimit = testkit.Ptr(40.0)
			cr := newField("2", fp)
			cr.SetGeneration(2)
			cr.Status.AppliedGeneration = tc.applied
			got, err := connectTo(t, api).Observe(t.Context(), cr)
			if err != nil {
				t.Fatal(err)
			}
			if got.ResourceUpToDate != tc.want {
				t.Errorf("ResourceUpToDate = %v, want %v", got.ResourceUpToDate, tc.want)
			}
		})
	}
}

func TestUpdateRecordsTheAppliedGeneration(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	cr := observed(fullSpec())
	cr.SetGeneration(3)
	cr.Status.AppliedGeneration = 2
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if cr.Status.AppliedGeneration != 3 {
		t.Errorf("appliedGeneration = %d, want 3", cr.Status.AppliedGeneration)
	}
}

func TestObserveLateInitializesRadioValueKeys(t *testing.T) {
	remote := `{"envelopeId":"envelope_abmxaesukiwyfeoh","envelopeItemId":"envelope_item_wvkcitrihaccstom","type":"RADIO","id":2,"secondaryId":"cmwqsshuz0006t12s0y1v190m","recipientId":1,"page":1,"positionX":"12.345","positionY":"30","width":"25","height":"4","customText":"","inserted":false,"fieldMeta":{"type":"radio","values":[{"id":1,"checked":true,"value":"Yes","label":"Yes please"}]}}`
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{remote}}
	fp := minimalSpec()
	fp.Type = "RADIO"
	fp.FieldMeta = nil
	cr := newField("2", fp)
	if _, err := connectTo(t, api).Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	want := &v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{ID: testkit.Ptr(1), Checked: testkit.Ptr(true), Value: "Yes"}}}
	if !reflect.DeepEqual(cr.Spec.ForProvider.FieldMeta, want) {
		t.Errorf("forProvider.fieldMeta\n got: %s\nwant: %s", testkit.Encode(t, cr.Spec.ForProvider.FieldMeta), testkit.Encode(t, want))
	}
}

func TestUpdateRejectedKeepsTheAppliedGeneration(t *testing.T) {
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"invalid"}`}}
	cr := observed(fullSpec())
	cr.SetGeneration(3)
	cr.Status.AppliedGeneration = 2
	_, err := connectTo(t, api).Update(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	if cr.Status.AppliedGeneration != 2 {
		t.Errorf("appliedGeneration = %d, want 2", cr.Status.AppliedGeneration)
	}
}
