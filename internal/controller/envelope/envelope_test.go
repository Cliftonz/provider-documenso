// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelope

import (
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

	"github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

const (
	envelopeID   = "envelope_ctyebzxbbibooztr"
	folderID     = "fld_templates"
	ndaJSON      = `{"internalVersion":2,"type":"TEMPLATE","status":"DRAFT","source":"TEMPLATE","visibility":"MANAGER_AND_ABOVE","templateType":"PRIVATE","id":"envelope_ctyebzxbbibooztr","secondaryId":"template_2","externalId":"nda-v1","createdAt":"2026-11-21T17:14:11.742Z","updatedAt":"2026-11-21T17:14:11.742Z","completedAt":null,"deletedAt":null,"title":"Full NDA","authOptions":{"globalAccessAuth":["ACCOUNT"],"globalActionAuth":[]},"formValues":null,"publicTitle":"","publicDescription":"","userId":3,"teamId":3,"folderId":"fld_templates","templateId":null,"documentMeta":{"signingOrder":"SEQUENTIAL","distributionMethod":"NONE","id":"cmwqo3rfd0007pz2sr8xox0ew","subject":"Please sign","message":"Thanks","timezone":"Europe/Berlin","dateFormat":"dd/MM/yyyy","redirectUrl":"https://example.com/done","typedSignatureEnabled":false,"uploadSignatureEnabled":true,"drawSignatureEnabled":true,"allowDictateNextSigner":true,"language":"de","emailSettings":{"recipientSigningRequest":false,"recipientRemoved":true,"recipientSigned":true,"documentPending":true,"documentCompleted":true,"documentDeleted":true,"ownerDocumentCompleted":true,"ownerRecipientExpired":true,"ownerDocumentCreated":false},"emailId":null,"emailReplyTo":"legal@example.com","envelopeExpirationPeriod":{"unit":"month","amount":3}},"recipients":[],"fields":[],"contents":[],"envelopeItems":[],"directLink":null,"team":{"id":3,"url":"personal_yahlczcymbxfldlr"},"user":{"id":3,"name":"documenso-e2e","email":"admin@documenso-e2e.local"}}`
	updatedJSON  = `{"internalVersion":2,"type":"TEMPLATE","status":"DRAFT","source":"TEMPLATE","visibility":"MANAGER_AND_ABOVE","templateType":"ORGANISATION","id":"envelope_ctyebzxbbibooztr","secondaryId":"template_2","externalId":"nda-v1","createdAt":"2026-11-21T17:14:11.742Z","updatedAt":"2026-11-21T17:14:12.889Z","completedAt":null,"deletedAt":null,"title":"Renamed NDA","authOptions":{"globalAccessAuth":[],"globalActionAuth":[]},"formValues":null,"publicTitle":"","publicDescription":"","userId":3,"teamId":3,"folderId":null}`
	fullNDATitle = "Full NDA"
	ndaTitle     = "NDA"
	titleKey     = "title"
)

type request struct {
	Method string
	Path   string
	Parts  []string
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
		var mediaType string
		var params map[string]string
		if ct := r.Header.Get("Content-Type"); ct != "" {
			var err error
			if mediaType, params, err = mime.ParseMediaType(ct); err != nil {
				t.Error(err)
			}
		}
		raw := readBody(t, r.Body)
		if mediaType == "multipart/form-data" {
			parts := multipart.NewReader(strings.NewReader(string(raw)), params["boundary"])
			for {
				p, err := parts.NextPart()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Error(err)
					return
				}
				got.Parts = append(got.Parts, p.FormName())
				if p.FormName() == "payload" {
					raw = readBody(t, p)
				}
			}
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

func readBody(t *testing.T, r io.Reader) []byte {
	raw, err := io.ReadAll(r)
	if err != nil {
		t.Error(err)
	}
	return raw
}

func newEnvelope(externalName string, fp v1alpha1.EnvelopeParameters) *v1alpha1.Envelope {
	cr := &v1alpha1.Envelope{Spec: v1alpha1.EnvelopeSpec{ForProvider: fp}}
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

func ndaSpec() v1alpha1.EnvelopeParameters {
	return v1alpha1.EnvelopeParameters{
		Title:            fullNDATitle,
		ExternalID:       ptr("nda-v1"),
		Visibility:       ptr("MANAGER_AND_ABOVE"),
		GlobalAccessAuth: []string{"ACCOUNT"},
		FolderID:         ptr(folderID),
		TemplateType:     ptr("PRIVATE"),
		Meta: &v1alpha1.EnvelopeMeta{
			Subject:                ptr("Please sign"),
			Message:                ptr("Thanks"),
			Timezone:               ptr("Europe/Berlin"),
			DateFormat:             ptr("dd/MM/yyyy"),
			DistributionMethod:     ptr("NONE"),
			SigningOrder:           ptr("SEQUENTIAL"),
			AllowDictateNextSigner: ptr(true),
			RedirectURL:            ptr("https://example.com/done"),
			Language:               ptr("de"),
			TypedSignatureEnabled:  ptr(false),
			UploadSignatureEnabled: ptr(true),
			DrawSignatureEnabled:   ptr(true),
			EmailReplyTo:           ptr("legal@example.com"),
			EmailSettings: &v1alpha1.EnvelopeEmailSettings{
				RecipientSigningRequest: ptr(false),
				RecipientRemoved:        ptr(true),
				RecipientSigned:         ptr(true),
				DocumentPending:         ptr(true),
				DocumentCompleted:       ptr(true),
				DocumentDeleted:         ptr(true),
				OwnerDocumentCompleted:  ptr(true),
				OwnerRecipientExpired:   ptr(true),
				OwnerDocumentCreated:    ptr(false),
			},
		},
	}
}

func TestObserveWithoutExternalNameDoesNotExist(t *testing.T) {
	api := &fakeAPI{}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api)
}

func TestObserveNotFoundDoesNotExist(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{`{"message":"Envelope could not be found"}`}}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
	assertReceived(t, api, request{Method: http.MethodGet, Path: "/api/v2/envelope/" + envelopeID})
}

func TestObserveDeletedEnvelopeDoesNotExist(t *testing.T) {
	deleted := strings.Replace(ndaJSON, `"deletedAt":null`, `"deletedAt":"2026-11-21T18:00:00.000Z"`, 1)
	api := &fakeAPI{status: http.StatusOK, responses: []string{deleted}}
	got, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, managed.ExternalObservation{}) {
		t.Errorf("observation = %+v, want resource not to exist", got)
	}
}

func TestObserveServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Observe(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("error = %v, want an error reporting HTTP 500", err)
	}
}

func TestObserveExistingEnvelopeLateInitializesAllButFolder(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{ndaJSON}}
	cr := newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: fullNDATitle})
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
		t.Errorf("forProvider\n got: %s\nwant: %s", encode(t, cr.Spec.ForProvider), encode(t, wantSpec))
	}
	wantAt := v1alpha1.EnvelopeObservation{
		ID:           envelopeID,
		SecondaryID:  "template_2",
		Type:         "TEMPLATE",
		Status:       "DRAFT",
		Source:       "TEMPLATE",
		Visibility:   "MANAGER_AND_ABOVE",
		TemplateType: "PRIVATE",
		ExternalID:   ptr("nda-v1"),
		Title:        fullNDATitle,
		FolderID:     ptr(folderID),
		UserID:       3,
		TeamID:       3,
		CreatedAt:    "2026-11-21T17:14:11.742Z",
		UpdatedAt:    "2026-11-21T17:14:11.742Z",
		AuthOptions:  v1alpha1.EnvelopeAuthOptions{GlobalAccessAuth: []string{"ACCOUNT"}, GlobalActionAuth: []string{}},
		DocumentMeta: v1alpha1.EnvelopeDocumentMeta{
			ID:                     "cmwqo3rfd0007pz2sr8xox0ew",
			Subject:                ptr("Please sign"),
			Message:                ptr("Thanks"),
			Timezone:               ptr("Europe/Berlin"),
			DateFormat:             ptr("dd/MM/yyyy"),
			DistributionMethod:     "NONE",
			SigningOrder:           "SEQUENTIAL",
			AllowDictateNextSigner: true,
			RedirectURL:            ptr("https://example.com/done"),
			Language:               "de",
			TypedSignatureEnabled:  false,
			UploadSignatureEnabled: true,
			DrawSignatureEnabled:   true,
			EmailReplyTo:           ptr("legal@example.com"),
			EmailSettings:          wantSpec.Meta.EmailSettings,
		},
	}
	if !reflect.DeepEqual(cr.Status.AtProvider, wantAt) {
		t.Errorf("atProvider\n got: %s\nwant: %s", encode(t, cr.Status.AtProvider), encode(t, wantAt))
	}
	if c := cr.GetCondition(xpv2.TypeReady); c.Reason != xpv2.ReasonAvailable {
		t.Errorf("ready condition = %+v, want Available", c)
	}
}

func TestObserveKeepsEmptyAuthListsForClearing(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{ndaJSON}}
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
		"FolderDiffers":            {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.FolderID = ptr("fld_other") }), want: false},
		"TitleDiffers":             {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Title = "Other" }), want: false},
		"ExternalIDDiffers":        {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.ExternalID = ptr("nda-v2") }), want: false},
		"VisibilityDiffers":        {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Visibility = ptr("ADMIN") }), want: false},
		"GlobalAccessAuthDiffers":  {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.GlobalAccessAuth = []string{"TWO_FACTOR_AUTH"} }), want: false},
		"GlobalActionAuthDiffers":  {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.GlobalActionAuth = []string{"PASSWORD"} }), want: false},
		"TemplateTypeDiffers":      {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.TemplateType = ptr("PUBLIC") }), want: false},
		"MetaSubjectDiffers":       {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.Subject = ptr("Other") }), want: false},
		"MetaLanguageDiffers":      {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.Language = ptr("en") }), want: false},
		"MetaBooleanDiffers":       {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.TypedSignatureEnabled = ptr(true) }), want: false},
		"MetaEmailIDDiffers":       {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.EmailID = ptr("email_1") }), want: false},
		"MetaEmailSettingsDiffers": {remote: ndaJSON, spec: with(func(fp *v1alpha1.EnvelopeParameters) { fp.Meta.EmailSettings.OwnerDocumentCreated = ptr(true) }), want: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &fakeAPI{status: http.StatusOK, responses: []string{tc.remote}}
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
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"id":"` + envelopeID + `"}`}}
	fp := ndaSpec()
	fp.GlobalActionAuth = []string{"PASSWORD"}
	fp.FolderIDRef = &xpv2.NamespacedReference{Name: "templates"}
	fp.Meta.EmailID = ptr("email_1")
	cr := newEnvelope("", fp)
	if _, err := connectTo(t, api).Create(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if got := meta.GetExternalName(cr); got != envelopeID {
		t.Errorf("external-name = %q, want %q", got, envelopeID)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/create",
		Parts:  []string{"payload"},
		Body: map[string]any{
			titleKey:           fullNDATitle,
			"type":             "TEMPLATE",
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
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"id":"` + envelopeID + `"}`}}
	if _, err := connectTo(t, api).Create(t.Context(), newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle})); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/create",
		Parts:  []string{"payload"},
		Body:   map[string]any{titleKey: ndaTitle, "type": "TEMPLATE"},
	})
}

func TestCreateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusUnauthorized, responses: []string{`{"message":"You do not have permission to set the action auth"}`}}
	_, err := connectTo(t, api).Create(t.Context(), newEnvelope("", v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("error = %v, want an error reporting HTTP 401", err)
	}
}

func TestUpdatePostsManagedFieldsAndRefreshesObservation(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	fp := ndaSpec()
	fp.FolderIDRef = &xpv2.NamespacedReference{Name: "templates"}
	cr := newEnvelope(envelopeID, fp)
	cr.Status.AtProvider.DocumentMeta.ID = "cmwqo3rfd0007pz2sr8xox0ew"
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/update",
		Body: map[string]any{
			"envelopeId": envelopeID,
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
		t.Errorf("atProvider = %s, want it refreshed from the update response", encode(t, at))
	}
	if at.DocumentMeta.ID != "cmwqo3rfd0007pz2sr8xox0ew" {
		t.Errorf("documentMeta = %s, want it kept since the update response has none", encode(t, at.DocumentMeta))
	}
}

func TestUpdateWithoutFolderMovesTemplateToRoot(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	if _, err := connectTo(t, api).Update(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle})); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/update",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data":       map[string]any{titleKey: ndaTitle, "globalAccessAuth": []any{}, "globalActionAuth": []any{}, "folderId": nil},
		},
	})
}

func TestUpdateWithEmptyAuthListsClearsThem(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{updatedJSON}}
	cr := newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle, GlobalAccessAuth: []string{}, GlobalActionAuth: []string{}})
	if _, err := connectTo(t, api).Update(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{
		Method: http.MethodPost,
		Path:   "/api/v2/envelope/update",
		Body: map[string]any{
			"envelopeId": envelopeID,
			"data":       map[string]any{titleKey: ndaTitle, "globalAccessAuth": []any{}, "globalActionAuth": []any{}, "folderId": nil},
		},
	})
}

func TestUpdateRejectedIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusBadRequest, responses: []string{`{"message":"invalid"}`}}
	_, err := connectTo(t, api).Update(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("error = %v, want an error reporting HTTP 400", err)
	}
}

func TestDeletePostsEnvelopeID(t *testing.T) {
	api := &fakeAPI{status: http.StatusOK, responses: []string{`{"success":true}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle})); err != nil {
		t.Fatal(err)
	}
	assertReceived(t, api, request{Method: http.MethodPost, Path: "/api/v2/envelope/delete", Body: map[string]any{"envelopeId": envelopeID}})
}

func TestDeleteNotFoundSucceeds(t *testing.T) {
	api := &fakeAPI{status: http.StatusNotFound, responses: []string{`{"message":"Envelope not found"}`}}
	if _, err := connectTo(t, api).Delete(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle})); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteServerErrorIsAnError(t *testing.T) {
	api := &fakeAPI{status: http.StatusInternalServerError, responses: []string{`{"message":"boom"}`}}
	_, err := connectTo(t, api).Delete(t.Context(), newEnvelope(envelopeID, v1alpha1.EnvelopeParameters{Title: ndaTitle}))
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
