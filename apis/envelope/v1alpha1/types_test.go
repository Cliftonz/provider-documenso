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
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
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

func ptr[T any](v T) *T {
	return &v
}

func TestEnvelopeValidation(t *testing.T) {
	kube := apiServer(t)

	rejected := map[string]struct {
		params v1alpha1.EnvelopeParameters
		want   string
	}{
		"bad-visibility": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Visibility: ptr("NOBODY")},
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
			params: v1alpha1.EnvelopeParameters{Title: "NDA", TemplateType: ptr("SHARED")},
			want:   `Unsupported value: "SHARED"`,
		},
		"bad-date-format": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{DateFormat: ptr("yyyy")}},
			want:   `Unsupported value: "yyyy"`,
		},
		"bad-distribution-method": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{DistributionMethod: ptr("SMS")}},
			want:   `Unsupported value: "SMS"`,
		},
		"bad-signing-order": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{SigningOrder: ptr("RANDOM")}},
			want:   `Unsupported value: "RANDOM"`,
		},
		"bad-language": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{Language: ptr("xx")}},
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
			params: v1alpha1.EnvelopeParameters{Title: "NDA", ExternalID: ptr(strings.Repeat("e", 256))},
			want:   "spec.forProvider.externalId: Too long",
		},
		"long-subject": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{Subject: ptr(strings.Repeat("s", 255))}},
			want:   "spec.forProvider.meta.subject: Too long",
		},
		"long-message": {
			params: v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{Message: ptr(strings.Repeat("m", 5001))}},
			want:   "spec.forProvider.meta.message: Too long",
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

	t.Run("length limits are inclusive", func(t *testing.T) {
		e := envelope("at-limits", v1alpha1.EnvelopeParameters{
			Title:      strings.Repeat("t", 255),
			ExternalID: ptr(strings.Repeat("e", 255)),
			Meta: &v1alpha1.EnvelopeMeta{
				Subject: ptr(strings.Repeat("s", 254)),
				Message: ptr(strings.Repeat("m", 5000)),
			},
		})
		if err := kube.Create(t.Context(), e); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("a fully specified envelope is accepted", func(t *testing.T) {
		e := envelope("valid", v1alpha1.EnvelopeParameters{
			Title:            "NDA",
			ExternalID:       ptr("nda-v1"),
			Visibility:       ptr("MANAGER_AND_ABOVE"),
			GlobalAccessAuth: []string{"ACCOUNT", "TWO_FACTOR_AUTH"},
			GlobalActionAuth: []string{"ACCOUNT", "PASSKEY", "TWO_FACTOR_AUTH", "PASSWORD"},
			FolderID:         ptr(templatesFolderID),
			TemplateType:     ptr("ORGANISATION"),
			Meta: &v1alpha1.EnvelopeMeta{
				Subject:                ptr("Please sign"),
				Message:                ptr("Thanks"),
				Timezone:               ptr("Europe/Berlin"),
				DateFormat:             ptr("dd/MM/yyyy"),
				DistributionMethod:     ptr("NONE"),
				SigningOrder:           ptr("SEQUENTIAL"),
				AllowDictateNextSigner: ptr(true),
				RedirectURL:            ptr("https://example.com/done"),
				Language:               ptr("pt-BR"),
				TypedSignatureEnabled:  ptr(true),
				UploadSignatureEnabled: ptr(false),
				DrawSignatureEnabled:   ptr(true),
				EmailID:                ptr("email_1"),
				EmailReplyTo:           ptr("legal@example.com"),
				EmailSettings: &v1alpha1.EnvelopeEmailSettings{
					RecipientSigningRequest: ptr(true),
					RecipientRemoved:        ptr(false),
					RecipientSigned:         ptr(true),
					DocumentPending:         ptr(false),
					DocumentCompleted:       ptr(true),
					DocumentDeleted:         ptr(false),
					OwnerDocumentCompleted:  ptr(true),
					OwnerRecipientExpired:   ptr(false),
					OwnerDocumentCreated:    ptr(true),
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
			e := envelope(fmt.Sprintf("date-format-%d", i), v1alpha1.EnvelopeParameters{Title: "NDA", Meta: &v1alpha1.EnvelopeMeta{DateFormat: ptr(f)}})
			if err := kube.Create(t.Context(), e); err != nil {
				t.Errorf("dateFormat %q: create error = %v, want none", f, err)
			}
		}
	})
}
