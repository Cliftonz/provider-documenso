// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1_test

import (
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	envelopev1alpha1 "github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
	"github.com/Cliftonz/provider-documenso/apis/envelopeitem/v1alpha1"
)

const ndaEnvelopeID = "envelope_ctyebzxbbibooztr"

func TestResolveEnvelopeIDFromEnvelopeExternalName(t *testing.T) {
	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{v1alpha1.SchemeBuilder.AddToScheme, envelopev1alpha1.SchemeBuilder.AddToScheme} {
		if err := add(s); err != nil {
			t.Fatal(err)
		}
	}
	envelope := &envelopev1alpha1.Envelope{ObjectMeta: metav1.ObjectMeta{Name: "nda", Namespace: "team-a"}}
	meta.SetExternalName(envelope, ndaEnvelopeID)
	kube := kfake.NewClientBuilder().WithScheme(s).WithObjects(envelope).Build()

	item := &v1alpha1.EnvelopeItem{
		ObjectMeta: metav1.ObjectMeta{Name: "nda-pdf", Namespace: "team-a"},
		Spec: v1alpha1.EnvelopeItemSpec{ForProvider: v1alpha1.EnvelopeItemParameters{
			EnvelopeIDRef: &xpv2.NamespacedReference{Name: "nda"},
			FileSecretRef: xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: "nda-pdf"}, Key: "nda.pdf"},
		}},
	}
	if err := item.ResolveReferences(t.Context(), kube); err != nil {
		t.Fatal(err)
	}
	if got := item.Spec.ForProvider.EnvelopeID; got != ndaEnvelopeID {
		t.Errorf("envelopeId = %q, want %q", got, ndaEnvelopeID)
	}
}
