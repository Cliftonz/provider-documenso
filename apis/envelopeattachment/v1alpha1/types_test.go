// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build envtest

package v1alpha1_test

import (
	"path/filepath"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/Cliftonz/provider-documenso/apis/envelopeattachment/v1alpha1"
)

func apiServer(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "envelopeattachment.documenso.m.clifton.quest_envelopeattachments.yaml")},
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

func attachment(name string, p v1alpha1.EnvelopeAttachmentParameters) *v1alpha1.EnvelopeAttachment {
	return &v1alpha1.EnvelopeAttachment{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.EnvelopeAttachmentSpec{ForProvider: p},
	}
}

func TestEnvelopeAttachmentValidation(t *testing.T) {
	kube := apiServer(t)

	t.Run("envelopeId is immutable", func(t *testing.T) {
		a := attachment("immutable-envelope", v1alpha1.EnvelopeAttachmentParameters{EnvelopeID: ndaEnvelopeID, Label: "Terms", URL: "https://example.com/terms"})
		if err := kube.Create(t.Context(), a); err != nil {
			t.Fatal(err)
		}
		a.Spec.ForProvider.EnvelopeID = "envelope_other"
		err := kube.Update(t.Context(), a)
		if err == nil || !strings.Contains(err.Error(), "envelopeId is immutable") {
			t.Errorf("update error = %v, want envelopeId is immutable", err)
		}
	})

	t.Run("envelopeId cannot be removed once set", func(t *testing.T) {
		a := attachment("removed-envelope", v1alpha1.EnvelopeAttachmentParameters{EnvelopeID: ndaEnvelopeID, EnvelopeIDRef: &xpv2.NamespacedReference{Name: "nda"}, Label: "Terms", URL: "https://example.com/terms"})
		if err := kube.Create(t.Context(), a); err != nil {
			t.Fatal(err)
		}
		a.Spec.ForProvider.EnvelopeID = ""
		err := kube.Update(t.Context(), a)
		if err == nil || !strings.Contains(err.Error(), "envelopeId is immutable") {
			t.Errorf("update error = %v, want envelopeId is immutable", err)
		}
	})

	t.Run("url must be a uri", func(t *testing.T) {
		err := kube.Create(t.Context(), attachment("bad-url", v1alpha1.EnvelopeAttachmentParameters{EnvelopeID: ndaEnvelopeID, Label: "Terms", URL: "not a url"}))
		if err == nil || !strings.Contains(err.Error(), "spec.forProvider.url") {
			t.Errorf("create error = %v, want url rejected", err)
		}
	})

	t.Run("an envelope must be given", func(t *testing.T) {
		err := kube.Create(t.Context(), attachment("no-envelope", v1alpha1.EnvelopeAttachmentParameters{Label: "Terms", URL: "https://example.com/terms"}))
		if err == nil || !strings.Contains(err.Error(), "one of envelopeId, envelopeIdRef or envelopeIdSelector is required") {
			t.Errorf("create error = %v, want an envelope to be required", err)
		}
	})

	t.Run("envelopeIdRef alone is accepted", func(t *testing.T) {
		a := attachment("envelope-ref", v1alpha1.EnvelopeAttachmentParameters{EnvelopeIDRef: &xpv2.NamespacedReference{Name: "nda"}, Label: "Terms", URL: "https://example.com/terms"})
		if err := kube.Create(t.Context(), a); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("envelopeIdSelector alone is accepted", func(t *testing.T) {
		a := attachment("envelope-selector", v1alpha1.EnvelopeAttachmentParameters{EnvelopeIDSelector: &xpv2.NamespacedSelector{MatchLabels: map[string]string{"app": "nda"}}, Label: "Terms", URL: "https://example.com/terms"})
		if err := kube.Create(t.Context(), a); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("empty label is rejected", func(t *testing.T) {
		err := kube.Create(t.Context(), attachment("empty-label", v1alpha1.EnvelopeAttachmentParameters{EnvelopeID: ndaEnvelopeID, URL: "https://example.com/terms"}))
		if err == nil || !strings.Contains(err.Error(), "spec.forProvider.label: Invalid value") {
			t.Errorf("create error = %v, want label too short", err)
		}
	})
}
