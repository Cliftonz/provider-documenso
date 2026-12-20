// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build envtest

package v1alpha1_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/testkit"
)

func apiServer(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "envelope.documenso.m.clifton.quest_envelopes.yaml")},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := env.Stop(); err != nil {
			t.Error(err)
		}
	})

	s := runtime.NewScheme()
	if err := v1alpha1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	kube, err := client.New(cfg, client.Options{Scheme: s})
	if err != nil {
		t.Fatal(err)
	}
	return kube
}

func envelope(name string, p v1alpha1.EnvelopeParameters) *v1alpha1.Envelope {
	return &v1alpha1.Envelope{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.EnvelopeSpec{ForProvider: p},
	}
}

func templateCopy(r v1alpha1.TemplateRecipient) v1alpha1.EnvelopeParameters {
	return v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Template: &v1alpha1.EnvelopeTemplate{ID: testkit.Ptr("env_tpl"), Recipients: []v1alpha1.TemplateRecipient{r}}}
}

func TestEnvelopeValidation(t *testing.T) {
	kube := apiServer(t)

	rejected := map[string]struct {
		params v1alpha1.EnvelopeParameters
		want   string
	}{
		"bad-visibility": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Visibility: testkit.Ptr("NOBODY")},
			want:   `Unsupported value: "NOBODY"`,
		},
		"bad-global-access-auth": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", GlobalAccessAuth: []string{"PASSKEY"}},
			want:   `Unsupported value: "PASSKEY"`,
		},
		"bad-global-action-auth": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", GlobalActionAuth: []string{"EXPLICIT_NONE"}},
			want:   `Unsupported value: "EXPLICIT_NONE"`,
		},
		"bad-template-type": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", TemplateType: testkit.Ptr("SHARED")},
			want:   `Unsupported value: "SHARED"`,
		},
		"bad-date-format": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{DateFormat: testkit.Ptr("yyyy")}},
			want:   `Unsupported value: "yyyy"`,
		},
		"bad-distribution-method": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{DistributionMethod: testkit.Ptr("SMS")}},
			want:   `Unsupported value: "SMS"`,
		},
		"bad-signing-order": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{SigningOrder: testkit.Ptr("RANDOM")}},
			want:   `Unsupported value: "RANDOM"`,
		},
		"bad-language": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{Language: testkit.Ptr("xx")}},
			want:   `Unsupported value: "xx"`,
		},
		"empty-title": {
			params: v1alpha1.EnvelopeParameters{Title: ""},
			want:   "spec.forProvider.title: Invalid value",
		},
		"long-title": {
			params: v1alpha1.EnvelopeParameters{Title: strings.Repeat("t", 256)},
			want:   "spec.forProvider.title: Too long",
		},
		"long-external-id": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", ExternalID: testkit.Ptr(strings.Repeat("e", 256))},
			want:   "spec.forProvider.externalId: Too long",
		},
		"long-subject": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{Subject: testkit.Ptr(strings.Repeat("s", 255))}},
			want:   "spec.forProvider.meta.subject: Too long",
		},
		"long-message": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{Message: testkit.Ptr(strings.Repeat("m", 5001))}},
			want:   "spec.forProvider.meta.message: Too long",
		},
		"bad-type": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "FORM"},
			want:   `Unsupported value: "FORM"`,
		},
		"template-type-on-document": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", TemplateType: testkit.Ptr("PRIVATE")},
			want:   "templateType applies only to templates",
		},
		"distribute-on-template": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "TEMPLATE", Distribute: testkit.Ptr(true)},
			want:   "distribute applies only to documents",
		},
		"cancel-on-template": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "TEMPLATE", Cancel: testkit.Ptr(true)},
			want:   "cancel applies only to documents",
		},
		"redistribute-on-template": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "TEMPLATE", Redistribute: testkit.Ptr("r1")},
			want:   "redistribute applies only to documents",
		},
		"empty-redistribute": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Redistribute: testkit.Ptr("")},
			want:   "spec.forProvider.redistribute in body should be at least 1 chars long",
		},
		"redistribute-and-cancel": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Redistribute: testkit.Ptr("r1"), Cancel: testkit.Ptr(true)},
			want:   "redistribute and cancel cannot both be set",
		},
		"cancel-reason-without-cancel": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", CancelReason: testkit.Ptr("Superseded")},
			want:   "cancelReason requires cancel",
		},
		"template-on-template": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "TEMPLATE", Template: &v1alpha1.EnvelopeTemplate{ID: testkit.Ptr("env_tpl")}},
			want:   "template applies only to documents",
		},
		"template-without-id-ref-or-selector": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Template: &v1alpha1.EnvelopeTemplate{}},
			want:   "one of id, idRef or idSelector is required",
		},
		"long-template-recipient-email": {
			params: templateCopy(v1alpha1.TemplateRecipient{ID: 7, Email: strings.Repeat("e", 255)}),
			want:   "spec.forProvider.template.recipients[0].email: Too long",
		},
		"long-template-recipient-name": {
			params: templateCopy(v1alpha1.TemplateRecipient{ID: 7, Email: "signer@example.com", Name: testkit.Ptr(strings.Repeat("n", 256))}),
			want:   "spec.forProvider.template.recipients[0].name: Too long",
		},
		"negative-template-recipient-signing-order": {
			params: templateCopy(v1alpha1.TemplateRecipient{ID: 7, Email: "signer@example.com", SigningOrder: testkit.Ptr(-1)}),
			want:   "spec.forProvider.template.recipients[0].signingOrder: Invalid value",
		},
	}
	for name, tc := range rejected {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), envelope(name, tc.params))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("create error = %v, want it to contain %q", err, tc.want)
			}
		})
	}

	t.Run("type defaults to TEMPLATE", func(t *testing.T) {
		e := envelope("default-type", v1alpha1.EnvelopeParameters{Title: "NDA"})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Fatal(err)
		}
		if e.Spec.ForProvider.Type != "TEMPLATE" {
			t.Errorf("type = %q, want TEMPLATE", e.Spec.ForProvider.Type)
		}
	})

	t.Run("a template with templateType is accepted", func(t *testing.T) {
		e := envelope("template-with-template-type", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "TEMPLATE", TemplateType: testkit.Ptr("PUBLIC")})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("a document without templateType is accepted", func(t *testing.T) {
		e := envelope("document", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT"})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("a document with distribute is accepted", func(t *testing.T) {
		e := envelope("distributed-document", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Distribute: testkit.Ptr(true)})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("a document with distribute and cancel is accepted", func(t *testing.T) {
		e := envelope("distributed-and-cancelled-document", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Distribute: testkit.Ptr(true), Cancel: testkit.Ptr(true)})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("a document with cancel and cancelReason is accepted", func(t *testing.T) {
		e := envelope("cancelled-document", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Cancel: testkit.Ptr(true), CancelReason: testkit.Ptr("Superseded")})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("a document with redistribute is accepted", func(t *testing.T) {
		e := envelope("redistributed-document", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Redistribute: testkit.Ptr("r1")})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("type is immutable", func(t *testing.T) {
		e := envelope("immutable-type", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "TEMPLATE"})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Fatal(err)
		}
		e.Spec.ForProvider.Type = "DOCUMENT"
		if err := kube.Update(t.Context(), e); err == nil || !strings.Contains(err.Error(), "type is immutable") {
			t.Errorf("update error = %v, want it to contain %q", err, "type is immutable")
		}
	})

	t.Run("template.id is filled once by the resolver and fixed afterwards", func(t *testing.T) {
		e := envelope("resolved-template", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Template: &v1alpha1.EnvelopeTemplate{IDRef: &xpv2.NamespacedReference{Name: "nda-template"}}})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Fatalf("create with idRef only: error = %v, want none", err)
		}
		e.Spec.ForProvider.Template.ID = testkit.Ptr("env_tpl")
		if err := kube.Update(t.Context(), e); err != nil {
			t.Fatalf("update adding the resolved id: error = %v, want none", err)
		}
		e.Spec.ForProvider.Template.ID = testkit.Ptr("env_other")
		if err := kube.Update(t.Context(), e); err == nil || !strings.Contains(err.Error(), "id is immutable") {
			t.Errorf("update changing id: error = %v, want it to contain %q", err, "id is immutable")
		}
	})

	t.Run("template recipients are immutable", func(t *testing.T) {
		e := envelope("immutable-recipients", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Template: &v1alpha1.EnvelopeTemplate{
			ID:         testkit.Ptr("env_tpl"),
			Recipients: []v1alpha1.TemplateRecipient{{ID: 7, Email: "signer@example.com"}},
		}})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Fatal(err)
		}
		e.Spec.ForProvider.Template.Recipients[0].Email = "other@example.com"
		if err := kube.Update(t.Context(), e); err == nil || !strings.Contains(err.Error(), "recipients are immutable") {
			t.Errorf("update error = %v, want it to contain %q", err, "recipients are immutable")
		}
	})

	t.Run("template cannot be added after creation", func(t *testing.T) {
		e := envelope("template-added", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT"})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Fatal(err)
		}
		e.Spec.ForProvider.Template = &v1alpha1.EnvelopeTemplate{ID: testkit.Ptr("env_tpl")}
		if err := kube.Update(t.Context(), e); err == nil || !strings.Contains(err.Error(), "template cannot be added or removed") {
			t.Errorf("update error = %v, want it to contain %q", err, "template cannot be added or removed")
		}
	})

	t.Run("a template recipient without email is rejected", func(t *testing.T) {
		u := &unstructured.Unstructured{Object: map[string]any{
			"apiVersion": v1alpha1.SchemeGroupVersion.String(),
			"kind":       v1alpha1.EnvelopeKind,
			"metadata":   map[string]any{"name": "recipient-without-email", "namespace": "default"},
			"spec": map[string]any{"forProvider": map[string]any{
				"title":    "NDA",
				"type":     "DOCUMENT",
				"template": map[string]any{"id": "env_tpl", "recipients": []any{map[string]any{"id": int64(7)}}},
			}},
		}}
		want := "spec.forProvider.template.recipients[0].email: Required value"
		if err := kube.Create(t.Context(), u); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("create error = %v, want it to contain %q", err, want)
		}
	})

	t.Run("a document from a template is accepted", func(t *testing.T) {
		e := envelope("template-copy", v1alpha1.EnvelopeParameters{Title: "NDA", Type: "DOCUMENT", Template: &v1alpha1.EnvelopeTemplate{
			ID:         testkit.Ptr("env_tpl"),
			Recipients: []v1alpha1.TemplateRecipient{{ID: 7, Email: "signer@example.com", Name: testkit.Ptr("Signer"), SigningOrder: testkit.Ptr(0)}},
		}})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("length limits are inclusive", func(t *testing.T) {
		e := envelope("at-limits", v1alpha1.EnvelopeParameters{
			Title:      strings.Repeat("t", 255),
			ExternalID: testkit.Ptr(strings.Repeat("e", 255)),
			Meta: &v1alpha1.EnvelopeMeta{
				Subject: testkit.Ptr(strings.Repeat("s", 254)),
				Message: testkit.Ptr(strings.Repeat("m", 5000)),
			},
		})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("a fully specified envelope is accepted", func(t *testing.T) {
		e := envelope("valid", v1alpha1.EnvelopeParameters{
			Title:            "NDA",
			ExternalID:       testkit.Ptr("nda-v1"),
			Visibility:       testkit.Ptr("MANAGER_AND_ABOVE"),
			GlobalAccessAuth: []string{"ACCOUNT", "TWO_FACTOR_AUTH"},
			GlobalActionAuth: []string{"ACCOUNT", "PASSKEY", "TWO_FACTOR_AUTH", "PASSWORD"},
			FolderID:         testkit.Ptr(templatesFolderID),
			TemplateType:     testkit.Ptr("ORGANISATION"),
			Meta: &v1alpha1.EnvelopeMeta{
				Subject:                testkit.Ptr("Please sign"),
				Message:                testkit.Ptr("Thanks"),
				Timezone:               testkit.Ptr("Europe/Berlin"),
				DateFormat:             testkit.Ptr("dd/MM/yyyy"),
				DistributionMethod:     testkit.Ptr("NONE"),
				SigningOrder:           testkit.Ptr("SEQUENTIAL"),
				AllowDictateNextSigner: testkit.Ptr(true),
				RedirectURL:            testkit.Ptr("https://example.com/done"),
				Language:               testkit.Ptr("pt-BR"),
				TypedSignatureEnabled:  testkit.Ptr(true),
				UploadSignatureEnabled: testkit.Ptr(false),
				DrawSignatureEnabled:   testkit.Ptr(true),
				EmailID:                testkit.Ptr("email_1"),
				EmailReplyTo:           testkit.Ptr("legal@example.com"),
				EmailSettings: &v1alpha1.EnvelopeEmailSettings{
					RecipientSigningRequest: testkit.Ptr(true),
					RecipientRemoved:        testkit.Ptr(false),
					RecipientSigned:         testkit.Ptr(true),
					DocumentPending:         testkit.Ptr(false),
					DocumentCompleted:       testkit.Ptr(true),
					DocumentDeleted:         testkit.Ptr(false),
					OwnerDocumentCompleted:  testkit.Ptr(true),
					OwnerRecipientExpired:   testkit.Ptr(false),
					OwnerDocumentCreated:    testkit.Ptr(true),
				},
			},
		})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("every documented dateFormat is accepted", func(t *testing.T) {
		for i, f := range []string{
			"yyyy-MM-dd hh:mm a", "yyyy-MM-dd", "dd/MM/yyyy", "dd-MM-yyyy", "MM/dd/yyyy", "yy-MM-dd",
			"MMMM dd, yyyy", "EEEE, MMMM dd, yyyy", "dd/MM/yyyy hh:mm a", "dd/MM/yyyy HH:mm", "dd-MM-yyyy hh:mm a",
			"dd-MM-yyyy HH:mm", "MM/dd/yyyy hh:mm a", "MM/dd/yyyy HH:mm", "dd.MM.yyyy", "dd.MM.yyyy HH:mm",
			"yyyy-MM-dd HH:mm", "yy-MM-dd hh:mm a", "yy-MM-dd HH:mm", "yyyy-MM-dd HH:mm:ss", "MMMM dd, yyyy hh:mm a",
			"MMMM dd, yyyy HH:mm", "EEEE, MMMM dd, yyyy hh:mm a", "EEEE, MMMM dd, yyyy HH:mm", "yyyy-MM-dd'T'HH:mm:ss.SSSXXX",
		} {
			e := envelope(fmt.Sprintf("date-format-%d", i), v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{DateFormat: testkit.Ptr(f)}})
			if err := kube.Create(t.Context(), e); err != nil {
				t.Errorf("dateFormat %q: create error = %v, want none", f, err)
			}
		}
	})
}
