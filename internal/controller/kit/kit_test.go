// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package kit

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource/fake"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/oapi-codegen/nullable"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/Cliftonz/provider-documenso/apis/v1beta1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/testkit"
)

const accountAuth = "ACCOUNT"

func respond(code int, status, body string) documenso.EnvelopeFieldGetResponse {
	return documenso.EnvelopeFieldGetResponse{
		Body:         []byte(body),
		HTTPResponse: &http.Response{StatusCode: code, Status: status},
	}
}

func TestCheckStatusAcceptsSuccess(t *testing.T) {
	for _, code := range []int{http.StatusOK, http.StatusCreated, http.StatusNoContent} {
		if err := CheckStatus("get field", respond(code, http.StatusText(code), "")); err != nil {
			t.Errorf("CheckStatus(%d) = %v, want nil", code, err)
		}
	}
}

func TestCheckStatusReportsActionStatusAndBody(t *testing.T) {
	for _, code := range []int{http.StatusMultipleChoices, http.StatusBadRequest, http.StatusNotFound, http.StatusInternalServerError} {
		status := http.StatusText(code)
		err := CheckStatus("get field", respond(code, status, `{"message":"nope"}`))
		if err == nil {
			t.Fatalf("CheckStatus(%d) = nil, want error", code)
		}
		for _, want := range []string{"get field", status, `{"message":"nope"}`} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("CheckStatus(%d) = %q, want it to contain %q", code, err, want)
			}
		}
	}
}

func TestNotFound(t *testing.T) {
	for code, want := range map[int]bool{http.StatusNotFound: true, http.StatusOK: false, http.StatusGone: false, http.StatusInternalServerError: false} {
		if got := NotFound(respond(code, http.StatusText(code), "")); got != want {
			t.Errorf("NotFound(%d) = %v, want %v", code, got, want)
		}
	}
}

func TestConnectHandsAuthenticatedClientToExternal(t *testing.T) {
	var gotPath, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, v1beta1.SchemeBuilder.AddToScheme} {
		if err := add(s); err != nil {
			t.Fatal(err)
		}
	}
	pc := &v1beta1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "default", Namespace: "team-a"},
		Spec: v1beta1.ProviderConfigSpec{Credentials: v1beta1.ProviderCredentials{
			Source: xpv2.CredentialsSourceSecret,
			CommonCredentialSelectors: xpv2.CommonCredentialSelectors{SecretRef: &xpv2.SecretKeySelector{
				SecretReference: xpv2.SecretReference{Name: "documenso-creds"},
				Key:             "credentials",
			}},
		}},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "documenso-creds", Namespace: "team-a"},
		Data:       map[string][]byte{"credentials": []byte(`{"token":"api_t","url":"` + srv.URL + `"}`)},
	}
	kube := kfake.NewClientBuilder().WithScheme(s).WithObjects(pc, secret).Build()

	cr := &fake.ModernManaged{ObjectMeta: metav1.ObjectMeta{Name: "envelope", Namespace: "team-a", UID: "envelope-uid"}}
	cr.SetProviderConfigReference(&xpv2.ProviderConfigReference{Kind: v1beta1.ProviderConfigKind, Name: "default"})

	var gotClient *documenso.ClientWithResponses
	newExternal := func(c *documenso.ClientWithResponses) managed.TypedExternalClient[*fake.ModernManaged] {
		gotClient = c
		return nil
	}

	if _, err := connector(kube, newExternal).Connect(t.Context(), cr); err != nil {
		t.Fatal(err)
	}
	if _, err := gotClient.EnvelopeFieldGetWithResponse(t.Context(), 7); err != nil {
		t.Fatal(err)
	}
	if want := "/api/v2/envelope/field/7"; gotPath != want {
		t.Errorf("request path = %q, want %q", gotPath, want)
	}
	if want := "api_t"; gotAuth != want {
		t.Errorf("Authorization = %q, want %q", gotAuth, want)
	}
}

func TestValueOfNilIsZero(t *testing.T) {
	if got := Value[string](nil); got != "" {
		t.Errorf("Value(nil) = %q, want empty", got)
	}
	if got := Value[[]string](nil); got != nil {
		t.Errorf("Value(nil) = %v, want nil", got)
	}
}

func TestValueOfPointerIsPointee(t *testing.T) {
	if got := Value(testkit.Ptr("x")); got != "x" {
		t.Errorf("Value(&x) = %q, want x", got)
	}
}

func TestNullableOfNilOrBlankIsNull(t *testing.T) {
	for _, s := range []*string{nil, testkit.Ptr("")} {
		if got := NullableOf[string](s); !got.IsNull() {
			t.Errorf("NullableOf(%v) = %v, want explicit null", s, got)
		}
	}
}

func TestNullableOfValueIsValue(t *testing.T) {
	if got := testkit.Encode(t, NullableOf[string](testkit.Ptr("fld_1"))); got != `"fld_1"` {
		t.Errorf("NullableOf(fld_1) = %s, want \"fld_1\"", got)
	}
}

func TestOptionalOfNullOrMissingIsNil(t *testing.T) {
	for _, n := range []nullable.Nullable[string]{nullable.NewNullNullable[string](), {}} {
		if got := Optional(n); got != nil {
			t.Errorf("Optional(%v) = %q, want nil", n, *got)
		}
	}
}

func TestOptionalOfBlankIsNil(t *testing.T) {
	if got := Optional(nullable.NewNullableWithValue("")); got != nil {
		t.Errorf("Optional(\"\") = %q, want nil", *got)
	}
}

func TestOptionalOfValueIsValue(t *testing.T) {
	if got := Optional(nullable.NewNullableWithValue("fld_1")); got == nil || *got != "fld_1" {
		t.Errorf("Optional(fld_1) = %v, want fld_1", got)
	}
}

func TestMustJSONEncodes(t *testing.T) {
	if got := string(MustJSON(map[string]any{"folderId": nil})); got != `{"folderId":null}` {
		t.Errorf("MustJSON = %s, want {\"folderId\":null}", got)
	}
}

func TestMustJSONPanicsOnUnencodableValue(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustJSON(chan) did not panic")
		}
	}()
	MustJSON(make(chan int))
}

type settings struct {
	Subject *string  `json:"subject,omitempty"`
	Auth    []string `json:"auth,omitempty"`
	Email   *email   `json:"email,omitempty"`
}

type email struct {
	Signed  *bool `json:"signed,omitempty"`
	Removed *bool `json:"removed,omitempty"`
}

func TestMustConvertMapsMatchingJSONFields(t *testing.T) {
	got := MustConvert[settings](map[string]any{"subject": "Sign", "auth": []string{accountAuth}, "id": "x", "email": map[string]bool{"signed": false}})
	want := settings{Subject: testkit.Ptr("Sign"), Auth: []string{accountAuth}, Email: &email{Signed: testkit.Ptr(false)}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MustConvert = %s, want %s", testkit.Encode(t, got), testkit.Encode(t, want))
	}
}

func TestLateInitializeFillsOnlyUnsetFields(t *testing.T) {
	spec := settings{Subject: testkit.Ptr("Mine"), Email: &email{Signed: testkit.Ptr(true)}}
	observed := settings{Subject: testkit.Ptr("Theirs"), Auth: []string{accountAuth}, Email: &email{Signed: testkit.Ptr(false), Removed: testkit.Ptr(false)}}
	if !LateInitialize(&spec, observed) {
		t.Error("LateInitialize = false, want true")
	}
	want := settings{Subject: testkit.Ptr("Mine"), Auth: []string{accountAuth}, Email: &email{Signed: testkit.Ptr(true), Removed: testkit.Ptr(false)}}
	if !reflect.DeepEqual(spec, want) {
		t.Errorf("spec = %s, want %s", testkit.Encode(t, spec), testkit.Encode(t, want))
	}
	if *observed.Subject != "Theirs" || *observed.Email.Signed {
		t.Errorf("observed changed to %s", testkit.Encode(t, observed))
	}
}

func TestLateInitializeReportsNoChangeWhenNothingIsUnset(t *testing.T) {
	spec := settings{Subject: testkit.Ptr("Mine"), Auth: []string{accountAuth}}
	if LateInitialize(&spec, settings{Subject: testkit.Ptr("Theirs")}) {
		t.Error("LateInitialize = true, want false")
	}
}

func TestSameJSONComparesEncodings(t *testing.T) {
	cases := map[string]struct {
		a, b settings
		want bool
	}{
		"Equal":         {a: settings{Subject: testkit.Ptr("x")}, b: settings{Subject: testkit.Ptr("x")}, want: true},
		"NilAndEmpty":   {a: settings{}, b: settings{Auth: []string{}}, want: true},
		"ValueDiffers":  {a: settings{Subject: testkit.Ptr("x")}, b: settings{Subject: testkit.Ptr("y")}, want: false},
		"UnsetAndSet":   {a: settings{}, b: settings{Subject: testkit.Ptr("y")}, want: false},
		"NestedDiffers": {a: settings{Email: &email{Signed: testkit.Ptr(true)}}, b: settings{Email: &email{Signed: testkit.Ptr(false)}}, want: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := SameJSON(tc.a, tc.b); got != tc.want {
				t.Errorf("SameJSON = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExactIDPathReplacesTheGeneratedIDSegment(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://documenso.test/api/v2/envelope/field/1.6777216e+07", nil)
	if err := ExactIDPath(16777217)(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	if got, want := req.URL.Path, "/api/v2/envelope/field/16777217"; got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}

func TestEnvelopeFrozen(t *testing.T) {
	cases := map[string]struct {
		status int
		body   string
		want   bool
	}{
		"Completed": {status: http.StatusOK, body: `{"id":"envelope_1","completedAt":"2026-12-01T00:00:00.000Z","deletedAt":null}`, want: true},
		"Deleted":   {status: http.StatusOK, body: `{"id":"envelope_1","completedAt":null,"deletedAt":"2026-12-01T00:00:00.000Z"}`, want: true},
		"Open":      {status: http.StatusOK, body: `{"id":"envelope_1","completedAt":null,"deletedAt":null}`, want: false},
		"Gone":      {status: http.StatusNotFound, body: `{"message":"Envelope could not be found"}`, want: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			api := &testkit.Server{Status: tc.status, Responses: []string{tc.body}}
			got, err := EnvelopeFrozen(t.Context(), testkit.Connect(t, api), "envelope_1")
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("EnvelopeFrozen = %v, want %v", got, tc.want)
			}
			testkit.AssertReceived(t, api, testkit.Request{Method: http.MethodGet, Path: "/api/v2/envelope/envelope_1"})
		})
	}
}

func TestEnvelopeFrozenReportsServerError(t *testing.T) {
	api := &testkit.Server{Status: http.StatusInternalServerError, Responses: []string{`{"message":"boom"}`}}
	if _, err := EnvelopeFrozen(t.Context(), testkit.Connect(t, api), "envelope_1"); err == nil || !strings.Contains(err.Error(), `get envelope "envelope_1"`) {
		t.Errorf("EnvelopeFrozen error = %v, want get envelope failure", err)
	}
}
