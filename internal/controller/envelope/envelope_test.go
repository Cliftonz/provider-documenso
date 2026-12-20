// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelope

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/testkit"
)

const (
	envelopeID      = "envelope_ctyebzxbbibooztr"
	folderID        = "fld_templates"
	ndaJSON         = `{"internalVersion":2,"type":"TEMPLATE","status":"DRAFT","source":"TEMPLATE","visibility":"MANAGER_AND_ABOVE","templateType":"PRIVATE","id":"envelope_ctyebzxbbibooztr","secondaryId":"template_2","externalId":"nda-v1","createdAt":"2026-11-21T17:14:11.742Z","updatedAt":"2026-11-21T17:14:11.742Z","completedAt":null,"deletedAt":null,"title":"Full NDA","authOptions":{"globalAccessAuth":["ACCOUNT"],"globalActionAuth":[]},"formValues":null,"publicTitle":"","publicDescription":"","userId":3,"teamId":3,"folderId":"fld_templates","templateId":null,"documentMeta":{"signingOrder":"SEQUENTIAL","distributionMethod":"NONE","id":"cmwqo3rfd0007pz2sr8xox0ew","subject":"Please sign","message":"Thanks","timezone":"Europe/Berlin","dateFormat":"dd/MM/yyyy","redirectUrl":"https://example.com/done","typedSignatureEnabled":false,"uploadSignatureEnabled":true,"drawSignatureEnabled":true,"allowDictateNextSigner":true,"language":"de","emailSettings":{"recipientSigningRequest":false,"recipientRemoved":true,"recipientSigned":true,"documentPending":true,"documentCompleted":true,"documentDeleted":true,"ownerDocumentCompleted":true,"ownerRecipientExpired":true,"ownerDocumentCreated":false},"emailId":null,"emailReplyTo":"legal@example.com","envelopeExpirationPeriod":{"unit":"month","amount":3}},"recipients":[],"fields":[],"contents":[],"envelopeItems":[],"directLink":null,"team":{"id":3,"url":"personal_yahlczcymbxfldlr"},"user":{"id":3,"name":"documenso-e2e","email":"admin@documenso-e2e.local"}}`
	updatedJSON     = `{"internalVersion":2,"type":"TEMPLATE","status":"DRAFT","source":"TEMPLATE","visibility":"MANAGER_AND_ABOVE","templateType":"ORGANISATION","id":"envelope_ctyebzxbbibooztr","secondaryId":"template_2","externalId":"nda-v1","createdAt":"2026-11-21T17:14:11.742Z","updatedAt":"2026-11-21T17:14:12.889Z","completedAt":null,"deletedAt":null,"title":"Renamed NDA","authOptions":{"globalAccessAuth":[],"globalActionAuth":[]},"formValues":null,"publicTitle":"","publicDescription":"","userId":3,"teamId":3,"folderId":null}`
	fullNDATitle    = "Full NDA"
	ndaTitle        = "NDA"
	titleKey        = "title"
	template        = "TEMPLATE"
	document        = "DOCUMENT"
	createPath      = "/api/v2/envelope/create"
	payloadField    = "payload"
	typeField       = "type"
	envelopeIDField = "envelopeId"
	statusPending   = "PENDING"
)

func connectTo(t *testing.T, api *testkit.Server) *external {
	t.Helper()
	return &external{client: testkit.Connect(t, api)}
}

func newEnvelope(externalName string, fp v1alpha1.EnvelopeParameters) *v1alpha1.Envelope {
	cr := &v1alpha1.Envelope{Spec: v1alpha1.EnvelopeSpec{ForProvider: fp}}
	meta.SetExternalName(cr, externalName)
	return cr
}

func ndaSpec() v1alpha1.EnvelopeParameters {
	return v1alpha1.EnvelopeParameters{
		Title:            fullNDATitle,
		Type:             template,
		ExternalID:       testkit.Ptr("nda-v1"),
		Visibility:       testkit.Ptr("MANAGER_AND_ABOVE"),
		GlobalAccessAuth: []string{"ACCOUNT"},
		FolderID:         testkit.Ptr(folderID),
		TemplateType:     testkit.Ptr("PRIVATE"),
		Meta: &v1alpha1.EnvelopeMeta{
			Subject:                testkit.Ptr("Please sign"),
			Message:                testkit.Ptr("Thanks"),
			Timezone:               testkit.Ptr("Europe/Berlin"),
			DateFormat:             testkit.Ptr("dd/MM/yyyy"),
			DistributionMethod:     testkit.Ptr("NONE"),
			SigningOrder:           testkit.Ptr("SEQUENTIAL"),
			AllowDictateNextSigner: testkit.Ptr(true),
			RedirectURL:            testkit.Ptr("https://example.com/done"),
			Language:               testkit.Ptr("de"),
			TypedSignatureEnabled:  testkit.Ptr(false),
			UploadSignatureEnabled: testkit.Ptr(true),
			DrawSignatureEnabled:   testkit.Ptr(true),
			EmailReplyTo:           testkit.Ptr("legal@example.com"),
			EmailSettings: &v1alpha1.EnvelopeEmailSettings{
				RecipientSigningRequest: testkit.Ptr(false),
				RecipientRemoved:        testkit.Ptr(true),
				RecipientSigned:         testkit.Ptr(true),
				DocumentPending:         testkit.Ptr(true),
				DocumentCompleted:       testkit.Ptr(true),
				DocumentDeleted:         testkit.Ptr(true),
				OwnerDocumentCompleted:  testkit.Ptr(true),
				OwnerRecipientExpired:   testkit.Ptr(true),
				OwnerDocumentCreated:    testkit.Ptr(false),
			},
		},
	}
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &testkit.Server{}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	testkit.AssertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &testkit.Server{Status: http.StatusNotFound, Responses: []string{`{"message":"Envelope could not be found"}`}}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID})
}

func TestObserveDeletedEnvelopeDoesNotExist(t *testing.T) {
	deleted := strings.Replace(ndaJSON, `"deletedAt":null`, `"deletedAt":"2026-11-21T18:00:00.000Z"`, 1)
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{deleted}}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusInternalServerError, Responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveExistingEnvelopeLateInitializesAllButFolder(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{ndaJSON}}
	cr := newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: fullNDATitle, Type: template})
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: false, ResourceLateInitialized: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	wantSpec := ndaSpec()
	wantSpec.FolderID = nil
	if !reflect.DeepEqual(cr.Spec.ForProvider, wantSpec) {
		t.Errorf("forProvider\n got: %s\nwant: %s", testkit.Encode(t, cr.Spec.ForProvider), testkit.Encode(t, wantSpec))
	}
	wantAt := v1alpha1.EnvelopeObservation{
		ID:           envelopeID,
		SecondaryID:  "template_2",
		Type:         template,
		Status:       "DRAFT",
		Source:       "TEMPLATE",
		Visibility:   "MANAGER_AND_ABOVE",
		TemplateType: "PRIVATE",
		ExternalID:   testkit.Ptr("nda-v1"),
		Title:        fullNDATitle,
		FolderID:     testkit.Ptr(folderID),
		UserID:       3,
		TeamID:       3,
		CreatedAt:    "2026-11-21T17:14:11.742Z",
		UpdatedAt:    "2026-11-21T17:14:11.742Z",
		AuthOptions:  v1alpha1.EnvelopeAuthOptions{GlobalAccessAuth: []string{"ACCOUNT"}, GlobalActionAuth: []string{}},
		DocumentMeta: v1alpha1.EnvelopeDocumentMeta{
			ID:                     "cmwqo3rfd0007pz2sr8xox0ew",
			Subject:                testkit.Ptr("Please sign"),
			Message:                testkit.Ptr("Thanks"),
			Timezone:               testkit.Ptr("Europe/Berlin"),
			DateFormat:             testkit.Ptr("dd/MM/yyyy"),
			DistributionMethod:     "NONE",
			SigningOrder:           "SEQUENTIAL",
			AllowDictateNextSigner: true,
			RedirectURL:            testkit.Ptr("https://example.com/done"),
			Language:               "de",
			TypedSignatureEnabled:  false,
			UploadSignatureEnabled: true,
			DrawSignatureEnabled:   true,
			EmailReplyTo:           testkit.Ptr("legal@example.com"),
			EmailSettings:          wantSpec.Meta.EmailSettings,
		},
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, wantAt) {
		t.Errorf("atProvider\n got: %s\nwant: %s", testkit.Encode(t, cr.Status.AtProvider), testkit.Encode(t, wantAt))
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
}

func TestObserveDocumentIgnoresRemoteTemplateType(t *testing.T) {
	remote := strings.Replace(ndaJSON, `"type":"TEMPLATE"`, `"type":"DOCUMENT"`, 1)
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{remote}}
	fp := ndaSpec()
	fp.Type = document
	fp.TemplateType = nil
	cr := newEnvelope(envelopeID, fp)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if tt := cr.Spec.ForProvider.TemplateType; tt != nil {
		t.Errorf("templateType = %q, want it left unset on a document", *tt)
	}
}

func TestObserveTypeMismatchIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{ndaJSON}}
	fp := ndaSpec()
	fp.Type = document
	fp.TemplateType = nil
	cr := newEnvelope(envelopeID, fp)
	_, err := connectTo(t, api).Observe(t.Context(), cr)
	want := "envelope " + envelopeID + " is a TEMPLATE, spec says DOCUMENT"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want it to contain %q", err, want)
	}
}

func TestObserveKeepsEmptyAuthListsForClearing(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{ndaJSON}}
	fp := ndaSpec()
	fp.GlobalAccessAuth = []string{}
	fp.GlobalActionAuth = []string{}
	cr := newEnvelope(envelopeID, fp)
	got, err := connectTo(t, api).Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if got.ResourceUpToDate {
		t.Error("ResourceUpToDate = true, want false so Update clears the remote globalAccessAuth")
	}
	if l := cr.Spec.ForProvider.GlobalAccessAuth; len(l) != 0 {
		t.Errorf("globalAccessAuth = %v, want it to stay empty", l)
	}
}

func TestObserveUpToDateComparesManagedFields(t *testing.T) {
	with := func(edit func(*v1alpha1.EnvelopeParameters)) v1alpha1.EnvelopeParameters {
		fp := ndaSpec()
		edit(&fp)
		return fp
	}
	atRoot := strings.Replace(ndaJSON, `"folderId":"fld_templates"`, `"folderId":null`, 1)
	cases := map[string]struct {
		remote string
		spec   v1alpha1.EnvelopeParameters
		want   bool
	}{
		"Matching":                 {remote: ndaJSON, spec: ndaSpec(), want: true},
		"MatchingWithFolderRef":    {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.FolderIDRef = &xpv2.NamespacedReference{Name: "templates"} }), want: true},
		"BothAtRoot":               {remote: atRoot, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.FolderID = nil }), want: true},
		"FolderUnsetButSetRemote":  {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.FolderID = nil }), want: false},
		"FolderSetButRootRemote":   {remote: atRoot, spec: ndaSpec(), want: false},
		"FolderDiffers":            {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.FolderID = testkit.Ptr("fld_other") }), want: false},
		"TitleDiffers":             {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Title = "Other" }), want: false},
		"ExternalIDDiffers":        {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.ExternalID = testkit.Ptr("nda-v2") }), want: false},
		"VisibilityDiffers":        {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Visibility = testkit.Ptr("ADMIN") }), want: false},
		"GlobalAccessAuthDiffers":  {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.GlobalAccessAuth = []string{"TWO_FACTOR_AUTH"} }), want: false},
		"GlobalActionAuthDiffers":  {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.GlobalActionAuth = []string{"PASSWORD"} }), want: false},
		"TemplateTypeDiffers":      {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.TemplateType = testkit.Ptr("PUBLIC") }), want: false},
		"MetaSubjectDiffers":       {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.Subject = testkit.Ptr("Other") }), want: false},
		"MetaLanguageDiffers":      {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.Language = testkit.Ptr("en") }), want: false},
		"MetaBooleanDiffers":       {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.TypedSignatureEnabled = testkit.Ptr(true) }), want: false},
		"MetaEmailIDDiffers":       {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.EmailID = testkit.Ptr("email_1") }), want: false},
		"MetaEmailSettingsDiffers": {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.EmailSettings.OwnerDocumentCreated = testkit.Ptr(true) }), want: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{tc.remote}}
			got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, tc.spec))
			if err != nil {
				t.Fatal(err)
			}
			if got.ResourceUpToDate != tc.want {
				t.Errorf("ResourceUpToDate = %v, want %v", got.ResourceUpToDate, tc.want)
			}
		})
	}
}

func TestCreatePostsTemplatePayloadWithoutFilesAndSetsExternalName(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `"}`}}
	fp := ndaSpec()
	fp.GlobalActionAuth = []string{"PASSWORD"}
	fp.FolderIDRef = &xpv2.NamespacedReference{Name: "templates"}
	fp.Meta.EmailID = testkit.Ptr("email_1")
	cr := newEnvelope("", fp)
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != envelopeID {
		t.Errorf("external-name = %q, want %q", got, envelopeID)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method:     http.MethodPost,
		Path:       createPath,
		FormFields: []string{payloadField},
		Body: map[string]any{
			titleKey:           fullNDATitle,
			typeField:          template,
			"externalId":       "nda-v1",
			"visibility":       "MANAGER_AND_ABOVE",
			"globalAccessAuth": []any{"ACCOUNT"},
			"globalActionAuth": []any{"PASSWORD"},
			"folderId":         folderID,
			"meta": map[string]any{
				"subject":                "Please sign",
				"message":                "Thanks",
				"timezone":               "Europe/Berlin",
				"dateFormat":             "dd/MM/yyyy",
				"distributionMethod":     "NONE",
				"signingOrder":           "SEQUENTIAL",
				"allowDictateNextSigner": true,
				"redirectUrl":            "https://example.com/done",
				"language":               "de",
				"typedSignatureEnabled":  false,
				"uploadSignatureEnabled": true,
				"drawSignatureEnabled":   true,
				"emailId":                "email_1",
				"emailReplyTo":           "legal@example.com",
				"emailSettings":          emailSettingsJSON,
			},
		},
	})
}

var emailSettingsJSON = map[string]any{
	"recipientSigningRequest": false,
	"recipientRemoved":        true,
	"recipientSigned":         true,
	"documentPending":         true,
	"documentCompleted":       true,
	"documentDeleted":         true,
	"ownerDocumentCompleted":  true,
	"ownerRecipientExpired":   true,
	"ownerDocumentCreated":    false,
}

func TestCreateMinimalTemplateSendsOnlyTitleAndType(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `"}`}}
	if _, err := connectTo(t, api).Create(t.Context(), newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: template})); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method:     http.MethodPost,
		Path:       createPath,
		FormFields: []string{payloadField},
		Body:       map[string]any{titleKey: ndaTitle, typeField: template},
	})
}

func TestCreateDocumentSendsDocumentType(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `"}`}}
	if _, err := connectTo(t, api).Create(t.Context(), newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: document})); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method:     http.MethodPost,
		Path:       createPath,
		FormFields: []string{payloadField},
		Body:       map[string]any{titleKey: ndaTitle, typeField: document},
	})
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusUnauthorized, Responses: []string{`{"message":"You do not have permission to set the action auth"}`}}
	_, err := connectTo(t, api).Create(t.Context(), newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("error = %v, want an error reporting HTTP 401", err)
	}
}

func TestUpdatePostsManagedFieldsAndRefreshesObservation(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	fp := ndaSpec()
	fp.FolderIDRef = &xpv2.NamespacedReference{Name: "templates"}
	cr := newEnvelope(envelopeID, fp)
	cr.Status.AtProvider.DocumentMeta.ID = "cmwqo3rfd0007pz2sr8xox0ew"
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/update",
		Body: map[string]any{
			envelopeIDField: envelopeID,
			"data": map[string]any{
				titleKey:           fullNDATitle,
				"externalId":       "nda-v1",
				"visibility":       "MANAGER_AND_ABOVE",
				"globalAccessAuth": []any{"ACCOUNT"},
				"globalActionAuth": []any{},
				"folderId":         folderID,
				"templateType":     "PRIVATE",
			},
			"meta": map[string]any{
				"subject":                "Please sign",
				"message":                "Thanks",
				"timezone":               "Europe/Berlin",
				"dateFormat":             "dd/MM/yyyy",
				"distributionMethod":     "NONE",
				"signingOrder":           "SEQUENTIAL",
				"allowDictateNextSigner": true,
				"redirectUrl":            "https://example.com/done",
				"language":               "de",
				"typedSignatureEnabled":  false,
				"uploadSignatureEnabled": true,
				"drawSignatureEnabled":   true,
				"emailReplyTo":           "legal@example.com",
				"emailSettings":          emailSettingsJSON,
			},
		},
	})
	at := cr.Status.AtProvider
	if at.Title != "Renamed NDA" || at.TemplateType != "ORGANISATION" || at.FolderID != nil || at.UpdatedAt != "2026-11-21T17:14:12.889Z" {
		t.Errorf("atProvider = %s, want it refreshed from the update response", testkit.Encode(t, at))
	}
	if at.DocumentMeta.ID != "cmwqo3rfd0007pz2sr8xox0ew" {
		t.Errorf("documentMeta = %s, want it kept since the update response has none", testkit.Encode(t, at.DocumentMeta))
	}
}

var titleOnlyUpdate = testkit.Request{
	Method: http.MethodPost,
	Path:   "/api/v2/envelope/update",
	Body: map[string]any{
		envelopeIDField: envelopeID,
		"data":          map[string]any{titleKey: ndaTitle, "globalAccessAuth": []any{}, "globalActionAuth": []any{}, "folderId": nil},
	},
}

func TestUpdateWithoutFolderMovesTemplateToRoot(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	if _, err := connectTo(t, api).Update(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle})); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate)
}

func TestUpdateWithEmptyAuthListsClearsThem(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	cr := newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle, GlobalAccessAuth: []string{}, GlobalActionAuth: []string{}})
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate)
}

func TestUpdateDocumentOmitsType(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	if _, err := connectTo(t, api).Update(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: document})); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate)
}

func TestUpdateRejectedIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsEnvelopeID(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle})); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodPost, Path: "/api/v2/envelope/delete", Body: map[string]any{envelopeIDField: envelopeID}})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &testkit.Server{Status: http.StatusNotFound, Responses: []string{`{"message":"Envelope not found"}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle})); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusInternalServerError, Responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Delete(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

const distributedJSON = `{}`

var distributeRequest = testkit.Request{Method: http.MethodPost, Path: "/api/v2/envelope/distribute", Body: map[string]any{envelopeIDField: envelopeID}}

func documentJSON(status string) string {
	return strings.NewReplacer(`"type":"TEMPLATE"`, `"type":"DOCUMENT"`, `"status":"DRAFT"`, `"status":"`+status+`"`).Replace(ndaJSON)
}

func distributedDocumentSpec() v1alpha1.EnvelopeParameters {
	fp := ndaSpec()
	fp.Type = document
	fp.TemplateType = nil
	fp.Distribute = testkit.Ptr(true)
	return fp
}

func TestObserveDraftDocumentToDistributeIsNotUpToDate(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{documentJSON("DRAFT")}}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, distributedDocumentSpec()))
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: false}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestObservePendingDocumentToDistributeIsUpToDate(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{documentJSON(statusPending)}}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, distributedDocumentSpec()))
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestCreateDocumentNeverSendsDistribute(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `"}`}}
	cr := newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: document, Distribute: testkit.Ptr(true)})
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method:     http.MethodPost,
		Path:       createPath,
		FormFields: []string{payloadField},
		Body:       map[string]any{titleKey: ndaTitle, typeField: document},
	})
}

func draftDocument(distribute *bool, status string) *v1alpha1.Envelope {
	cr := newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: document, Distribute: distribute})
	cr.Status.AtProvider.Status = status
	return cr
}

func TestUpdateDistributesOnceAfterTheRegularUpdate(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON, distributedJSON}}
	cr := draftDocument(testkit.Ptr(true), "DRAFT")
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate, distributeRequest)
	if s := cr.Status.AtProvider.Status; s != statusPending {
		t.Errorf("status = %q, want PENDING", s)
	}
}

func TestUpdateDistributesAloneWhenNothingElseChanged(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{documentJSON("DRAFT"), distributedJSON}}
	e := connectTo(t, api)
	cr := newEnvelope(envelopeID, distributedDocumentSpec())
	if _, err := e.Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID}, distributeRequest)
}

func TestUpdateDoesNotDistribute(t *testing.T) {
	cases := map[string]*v1alpha1.Envelope{
		"AlreadyPending":  draftDocument(testkit.Ptr(true), statusPending),
		"DistributeUnset": draftDocument(nil, "DRAFT"),
		"DistributeFalse": draftDocument(testkit.Ptr(false), "DRAFT"),
	}
	for name, cr := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
			if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
				t.Fatal(err)
			}
			testkit.AssertReceived(t, api, titleOnlyUpdate)
		})
	}
}

func TestUpdateDistributeRejectedIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{documentJSON("DRAFT"), `{"message":"Signers must have at least one signature field."}`}}
	e := connectTo(t, api)
	cr := newEnvelope(envelopeID, distributedDocumentSpec())
	if _, err := e.Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	api.Status = http.StatusBadRequest
	_, err := e.Update(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID}, distributeRequest)
}

func TestUpdateRejectedSkipsDistribute(t *testing.T) {
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), draftDocument(testkit.Ptr(true), "DRAFT"))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate)
}

const templateEnvelopeID = "env_tpl"

func templateCopySpec(distribute *bool) v1alpha1.EnvelopeParameters {
	return v1alpha1.EnvelopeParameters{
		Title: ndaTitle,
		Type:  document,
		Template: &v1alpha1.EnvelopeTemplate{
			ID:         testkit.Ptr(templateEnvelopeID),
			Recipients: []v1alpha1.TemplateRecipient{{ID: 7, Email: "signer@example.com", Name: testkit.Ptr("Signer")}},
		},
		Distribute: distribute,
	}
}

func useRequest(body map[string]any) testkit.Request {
	return testkit.Request{Method: http.MethodPost, Path: "/api/v2/envelope/use", FormFields: []string{payloadField}, Body: body}
}

var templateRecipientsJSON = []any{map[string]any{"id": float64(7), "email": "signer@example.com", "name": "Signer"}}

func TestCreateFromTemplatePostsUsePayloadAndSetsExternalName(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `","recipients":[]}`}}
	cr := newEnvelope("", templateCopySpec(testkit.Ptr(true)))
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != envelopeID {
		t.Errorf("external-name = %q, want %q", got, envelopeID)
	}
	testkit.AssertReceived(t, api, useRequest(map[string]any{
		envelopeIDField:      templateEnvelopeID,
		"recipients":         templateRecipientsJSON,
		"distributeDocument": true,
	}))
}

func TestCreateFromTemplateWithoutDistributeOmitsDistributeDocument(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `","recipients":[]}`}}
	if _, err := connectTo(t, api).Create(t.Context(), newEnvelope("", templateCopySpec(nil))); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, useRequest(map[string]any{
		envelopeIDField: templateEnvelopeID,
		"recipients":    templateRecipientsJSON,
	}))
}

func TestObserveTemplateCopyIgnoresTemplateForDrift(t *testing.T) {
	remote := strings.Replace(documentJSON("DRAFT"), `"templateId":null`, `"templateId":2`, 1)
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{remote}}
	fp := ndaSpec()
	fp.Type = document
	fp.TemplateType = nil
	fp.Template = templateCopySpec(nil).Template
	fp.Template.IDRef = &xpv2.NamespacedReference{Name: "nda"}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, fp))
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
}

func TestUpdateTemplateCopyOmitsTemplate(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
	if _, err := connectTo(t, api).Update(t.Context(), newEnvelope(envelopeID, templateCopySpec(nil))); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate)
}

func TestCreateFromTemplateSendsExternalIDFolderAndSigningOrder(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `","recipients":[]}`}}
	fp := templateCopySpec(nil)
	fp.ExternalID = testkit.Ptr("nda-v1")
	fp.FolderID = testkit.Ptr(folderID)
	fp.Template.Recipients[0].SigningOrder = testkit.Ptr(2)
	if _, err := connectTo(t, api).Create(t.Context(), newEnvelope("", fp)); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, useRequest(map[string]any{
		envelopeIDField: templateEnvelopeID,
		"externalId":    "nda-v1",
		"folderId":      folderID,
		"recipients":    []any{map[string]any{"id": float64(7), "email": "signer@example.com", "name": "Signer", "signingOrder": float64(2)}},
	}))
}

func TestCreateFromTemplateRejectedIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"Template not found"}`}}
	cr := newEnvelope("", templateCopySpec(nil))
	_, err := connectTo(t, api).Create(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	if got := meta.GetExternalName(cr); got != "" {
		t.Errorf("external-name = %q, want it unset", got)
	}
}

func withTemplateID(remote string) string {
	return strings.Replace(remote, `"templateId":null`, `"templateId":2`, 1)
}

func TestPendingTemplateCopyToDistributeIsNotSentAgain(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{withTemplateID(documentJSON(statusPending))}}
	e := connectTo(t, api)
	fp := distributedDocumentSpec()
	fp.Template = templateCopySpec(nil).Template
	cr := newEnvelope(envelopeID, fp)
	got, err := e.Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	if _, err := e.Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID})
}

func TestTemplateCopyWithoutFolderMovesToRoot(t *testing.T) {
	remote := strings.Replace(withTemplateID(documentJSON("DRAFT")), `"folderId":"fld_templates"`, `"folderId":"fld_tpl"`, 1)
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{remote, updatedJSON}}
	e := connectTo(t, api)
	fp := ndaSpec()
	fp.Type = document
	fp.TemplateType = nil
	fp.FolderID = nil
	fp.Template = templateCopySpec(nil).Template
	cr := newEnvelope(envelopeID, fp)
	got, err := e.Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	if got.ResourceUpToDate {
		t.Error("ResourceUpToDate = true, want false so Update moves the copy to the root folder")
	}
	if _, err := e.Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if len(api.Received) != 2 || api.Received[1].Path != "/api/v2/envelope/update" {
		t.Fatalf("received requests = %#v, want a get then an update", api.Received)
	}
	data := api.Received[1].Body["data"].(map[string]any)
	if folder, sent := data["folderId"]; !sent || folder != nil {
		t.Errorf("update data folderId = %v (sent %v), want null", folder, sent)
	}
}

const cancelReason = "Superseded by v2"

var cancelRequest = testkit.Request{Method: http.MethodPost, Path: "/api/v2/envelope/cancel", Body: map[string]any{envelopeIDField: envelopeID, "reason": cancelReason}}

func cancelledDocumentSpec() v1alpha1.EnvelopeParameters {
	fp := ndaSpec()
	fp.Type = document
	fp.TemplateType = nil
	fp.Cancel = testkit.Ptr(true)
	fp.CancelReason = testkit.Ptr(cancelReason)
	return fp
}

func TestObserveDocumentToCancel(t *testing.T) {
	cases := map[string]bool{
		statusPending: false,
		"CANCELLED":   true,
		"DRAFT":       true,
	}
	for status, upToDate := range cases {
		t.Run(status, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{documentJSON(status)}}
			got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, cancelledDocumentSpec()))
			if err != nil {
				t.Fatal(err)
			}
			want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: upToDate}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("observation = %+v, want %+v", got, want)
			}
		})
	}
}

func TestCreateDocumentNeverSendsCancel(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `"}`}}
	cr := newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: document, Cancel: testkit.Ptr(true), CancelReason: testkit.Ptr(cancelReason)})
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method:     http.MethodPost,
		Path:       createPath,
		FormFields: []string{payloadField},
		Body:       map[string]any{titleKey: ndaTitle, typeField: document},
	})
}

func documentWithStatus(cancel *bool, reason *string, status string) *v1alpha1.Envelope {
	cr := newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: document, Cancel: cancel, CancelReason: reason})
	cr.Status.AtProvider.Status = status
	return cr
}

func TestUpdateCancelsOnceAfterTheRegularUpdate(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON, `{"success":true}`}}
	cr := documentWithStatus(testkit.Ptr(true), testkit.Ptr(cancelReason), statusPending)
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate, cancelRequest)
	if s := cr.Status.AtProvider.Status; s != "CANCELLED" {
		t.Errorf("status = %q, want CANCELLED", s)
	}
}

func TestUpdateCancelsWithoutReason(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON, `{"success":true}`}}
	if _, err := connectTo(t, api).Update(t.Context(), documentWithStatus(testkit.Ptr(true), nil, statusPending)); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate, testkit.Request{Method: http.MethodPost, Path: "/api/v2/envelope/cancel", Body: map[string]any{envelopeIDField: envelopeID}})
}

func TestUpdateDoesNotCancel(t *testing.T) {
	cases := map[string]*v1alpha1.Envelope{
		"AlreadyCancelled": documentWithStatus(testkit.Ptr(true), nil, "CANCELLED"),
		"CancelUnset":      documentWithStatus(nil, nil, statusPending),
		"CancelFalse":      documentWithStatus(testkit.Ptr(false), nil, statusPending),
	}
	for name, cr := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
			if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
				t.Fatal(err)
			}
			testkit.AssertReceived(t, api, titleOnlyUpdate)
		})
	}
}

func TestUpdateCancelRejectedIsAnError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{documentJSON(statusPending), `{"message":"Envelope cannot be cancelled"}`}}
	e := connectTo(t, api)
	cr := newEnvelope(envelopeID, cancelledDocumentSpec())
	if _, err := e.Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	api.Status = http.StatusBadRequest
	_, err := e.Update(t.Context(), cr)
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	if s := cr.Status.AtProvider.Status; s != statusPending {
		t.Errorf("status = %q, want PENDING", s)
	}
	testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID}, cancelRequest)
}

func TestUpdateRejectedSkipsCancel(t *testing.T) {
	api := &testkit.Server{Status: http.StatusBadRequest, Responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), documentWithStatus(testkit.Ptr(true), nil, statusPending))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate)
}

const redistributeToken = "reminder-1"

func pendingWithRecipients(recipients string) string {
	return strings.Replace(documentJSON(statusPending), `"recipients":[]`, `"recipients":`+recipients, 1)
}

var (
	getEnvelope         = testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID}
	mixedRecipients     = `[{"id":7,"signingStatus":"NOT_SIGNED"},{"id":8,"signingStatus":"SIGNED"},{"id":9,"signingStatus":"NOT_SIGNED"}]`
	redistributedJSON   = `{"success":true,"id":"` + envelopeID + `","recipients":[]}`
	redistributeRequest = testkit.Request{Method: http.MethodPost, Path: "/api/v2/envelope/redistribute", Body: map[string]any{envelopeIDField: envelopeID, "recipients": []any{7.0, 9.0}}}
)

func redistributedDocument(token *string, recorded, status string) *v1alpha1.Envelope {
	cr := newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: document, Redistribute: token})
	cr.Status.AtProvider.Status = status
	cr.Status.Redistributed = recorded
	return cr
}

func TestObserveDocumentToRedistribute(t *testing.T) {
	cases := map[string]struct {
		status   string
		recorded string
		upToDate bool
	}{
		"PendingWithNewToken":      {status: statusPending, upToDate: false},
		"PendingWithRecordedToken": {status: statusPending, recorded: redistributeToken, upToDate: true},
		"DraftWithNewToken":        {status: "DRAFT", upToDate: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{documentJSON(tc.status)}}
			fp := ndaSpec()
			fp.Type = document
			fp.TemplateType = nil
			fp.Redistribute = testkit.Ptr(redistributeToken)
			cr := newEnvelope(envelopeID, fp)
			cr.Status.Redistributed = tc.recorded
			got, err := connectTo(t, api).Observe(t.Context(), cr)
			if err != nil {
				t.Fatal(err)
			}
			want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: tc.upToDate}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("observation = %+v, want %+v", got, want)
			}
		})
	}
}

func TestCreateDocumentNeverSendsRedistribute(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{`{"id":"` + envelopeID + `"}`}}
	cr := newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle, Type: document, Distribute: testkit.Ptr(true), Redistribute: testkit.Ptr(redistributeToken)})
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, testkit.Request{
		Method:     http.MethodPost,
		Path:       createPath,
		FormFields: []string{payloadField},
		Body:       map[string]any{titleKey: ndaTitle, typeField: document},
	})
}

func TestUpdateRedistributesOnceToRecipientsWhoHaveNotSigned(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON, pendingWithRecipients(mixedRecipients), redistributedJSON}}
	cr := redistributedDocument(testkit.Ptr(redistributeToken), "", statusPending)
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate, getEnvelope, redistributeRequest)
	if got := cr.Status.Redistributed; got != redistributeToken {
		t.Errorf("redistributed = %q, want %q", got, redistributeToken)
	}
}

func TestUpdateWithEveryRecipientSignedRecordsTheTokenWithoutRedistributing(t *testing.T) {
	signed := `[{"id":7,"signingStatus":"SIGNED"},{"id":8,"signingStatus":"SIGNED"}]`
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON, pendingWithRecipients(signed)}}
	cr := redistributedDocument(testkit.Ptr(redistributeToken), "", statusPending)
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	testkit.AssertReceived(t, api, titleOnlyUpdate, getEnvelope)
	if got := cr.Status.Redistributed; got != redistributeToken {
		t.Errorf("redistributed = %q, want %q", got, redistributeToken)
	}
}

func TestUpdateDoesNotRedistribute(t *testing.T) {
	cases := map[string]*v1alpha1.Envelope{
		"TokenRecorded":     redistributedDocument(testkit.Ptr(redistributeToken), redistributeToken, statusPending),
		"RedistributeUnset": redistributedDocument(nil, "", statusPending),
		"NotPending":        redistributedDocument(testkit.Ptr(redistributeToken), "", "DRAFT"),
	}
	for name, cr := range cases {
		t.Run(name, func(t *testing.T) {
			recorded := cr.Status.Redistributed
			api := &testkit.Server{Status: http.StatusOK, Responses: []string{updatedJSON}}
			if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
				t.Fatal(err)
			}
			testkit.AssertReceived(t, api, titleOnlyUpdate)
			if got := cr.Status.Redistributed; got != recorded {
				t.Errorf("redistributed = %q, want %q", got, recorded)
			}
		})
	}
}

func connectFailingAt(t *testing.T, failingPath string, status int) (*external, *[]string) {
	t.Helper()
	var paths []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		body := updatedJSON
		if r.URL.Path == getEnvelope.Path {
			body = pendingWithRecipients(mixedRecipients)
		}
		if r.URL.Path == failingPath {
			w.WriteHeader(status)
			body = `{"message":"rejected"}`
		}
		if _, err := io.WriteString(w, body); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(ts.Close)
	client, err := documenso.NewClientWithResponses(ts.URL + "/api/v2")
	if err != nil {
		t.Fatal(err)
	}
	return &external{client: client}, &paths
}

func TestUpdateRedistributeFailures(t *testing.T) {
	cases := map[string]struct {
		failingPath string
		status      int
		wantPaths   []string
	}{
		"RedistributeRejected":    {redistributeRequest.Path, http.StatusBadRequest, []string{titleOnlyUpdate.Path, getEnvelope.Path, redistributeRequest.Path}},
		"RecipientLookupRejected": {getEnvelope.Path, http.StatusInternalServerError, []string{titleOnlyUpdate.Path, getEnvelope.Path}},
		"UpdateRejected":          {titleOnlyUpdate.Path, http.StatusBadRequest, []string{titleOnlyUpdate.Path}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e, paths := connectFailingAt(t, tc.failingPath, tc.status)
			cr := redistributedDocument(testkit.Ptr(redistributeToken), "", statusPending)
			_, err := e.Update(t.Context(), cr)
			if err == nil || !strings.Contains(err.Error(), fmt.Sprint(tc.status)) {
				t.Errorf("error = %v, want an error reporting HTTP %d", err, tc.status)
			}
			if !reflect.DeepEqual(*paths, tc.wantPaths) {
				t.Errorf("requested paths = %v, want %v", *paths, tc.wantPaths)
			}
			if got := cr.Status.Redistributed; got != "" {
				t.Errorf("redistributed = %q, want it unrecorded", got)
			}
		})
	}
}

func TestDistributeRecordsTheRedistributeTokenSoPendingDoesNotResend(t *testing.T) {
	api := &testkit.Server{Status: http.StatusOK, Responses: []string{documentJSON("DRAFT"), distributedJSON, documentJSON(statusPending)}}
	e := connectTo(t, api)
	fp := distributedDocumentSpec()
	fp.Redistribute = testkit.Ptr("t1")
	cr := newEnvelope(envelopeID, fp)
	if _, err := e.Observe(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := cr.Status.Redistributed; got != "t1" {
		t.Errorf("redistributed after distribute = %q, want t1", got)
	}
	got, err := e.Observe(t.Context(), cr)
	if err != nil {
		t.Fatal(err)
	}
	want := managed.ExternalObservation{ResourceExists: true, ResourceUpToDate: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("observation = %+v, want %+v", got, want)
	}
	testkit.AssertReceived(t, api, getEnvelope, distributeRequest, getEnvelope)
}
