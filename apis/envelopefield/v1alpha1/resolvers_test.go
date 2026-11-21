// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1_test

import (
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	kfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	envelopev1alpha1 "github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
	"github.com/Cliftonz/provider-documenso/apis/envelopefield/v1alpha1"
	envelopeitemv1alpha1 "github.com/Cliftonz/provider-documenso/apis/envelopeitem/v1alpha1"
	enveloperecipientv1alpha1 "github.com/Cliftonz/provider-documenso/apis/enveloperecipient/v1alpha1"
)

const (
	ndaEnvelopeID = "envelope_ctyebzxbbibooztr"
	ndaItemID     = "envelope_item_wvkcitrihaccstom"
	signerID      = "7"
)

func TestResolveReferencesFromExternalNames(t *testing.T) {
	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{
		v1alpha1.SchemeBuilder.AddToScheme,
		envelopev1alpha1.SchemeBuilder.AddToScheme,
		envelopeitemv1alpha1.SchemeBuilder.AddToScheme,
		enveloperecipientv1alpha1.SchemeBuilder.AddToScheme,
	} {
		if err := add(s); err != nil {
			t.Fatal(err)
		}
	}
	named := func(o client.Object, externalName string) client.Object {
		o.SetName("nda")
		o.SetNamespace("team-a")
		meta.SetExternalName(o, externalName)
		return o
	}
	kube := kfake.NewClientBuilder().WithScheme(s).WithObjects(
		named(&envelopev1alpha1.Envelope{}, ndaEnvelopeID),
		named(&envelopeitemv1alpha1.EnvelopeItem{}, ndaItemID),
		named(&enveloperecipientv1alpha1.EnvelopeRecipient{}, signerID),
	).Build()

	field := &v1alpha1.EnvelopeField{
		ObjectMeta: metav1.ObjectMeta{Name: "signature", Namespace: "team-a"},
		Spec: v1alpha1.EnvelopeFieldSpec{ForProvider: v1alpha1.EnvelopeFieldParameters{
			EnvelopeIDRef:     &xpv2.NamespacedReference{Name: "nda"},
			RecipientIDRef:    &xpv2.NamespacedReference{Name: "nda"},
			EnvelopeItemIDRef: &xpv2.NamespacedReference{Name: "nda"},
		}},
	}
	if err := field.ResolveReferences(t.Context(), kube); err != nil {
		t.Fatal(err)
	}
	fp := field.Spec.ForProvider
	if fp.EnvelopeID != ndaEnvelopeID || fp.RecipientID != signerID || fp.EnvelopeItemID != ndaItemID {
		t.Errorf("resolved envelopeId, recipientId, envelopeItemId = %q, %q, %q, want %q, %q, %q", fp.EnvelopeID, fp.RecipientID, fp.EnvelopeItemID, ndaEnvelopeID, signerID, ndaItemID)
	}
}
