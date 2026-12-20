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

	"github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
	folderv1alpha1 "github.com/Cliftonz/provider-documenso/apis/folder/v1alpha1"
)

const templatesFolderID = "fld_templates"

func TestResolveFolderIDFromFolderExternalName(t *testing.T) {
	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{v1alpha1.SchemeBuilder.AddToScheme, folderv1alpha1.SchemeBuilder.AddToScheme} {
		if err := add(s); err != nil {
			t.Fatal(err)
		}
	}
	folder := &folderv1alpha1.Folder{ObjectMeta: metav1.ObjectMeta{Name: "templates", Namespace: "team-a"}}
	meta.SetExternalName(folder, templatesFolderID)
	kube := kfake.NewClientBuilder().WithScheme(s).WithObjects(folder).Build()

	envelope := &v1alpha1.Envelope{
		ObjectMeta: metav1.ObjectMeta{Name: "nda", Namespace: "team-a"},
		Spec: v1alpha1.EnvelopeSpec{ForProvider: v1alpha1.EnvelopeParameters{
			Title:       "NDA",
			FolderIDRef: &xpv2.NamespacedReference{Name: "templates"},
		}},
	}
	if err := envelope.ResolveReferences(t.Context(), kube); err != nil {
		t.Fatal(err)
	}
	if got := envelope.Spec.ForProvider.FolderID; got == nil || *got != templatesFolderID {
		t.Errorf("folderId = %v, want %q", got, templatesFolderID)
	}
}

func TestResolveTemplateIDFromEnvelopeExternalName(t *testing.T) {
	s := runtime.NewScheme()
	if err := v1alpha1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	template := &v1alpha1.Envelope{ObjectMeta: metav1.ObjectMeta{Name: "nda-template", Namespace: "team-a"}}
	meta.SetExternalName(template, "env_tpl")
	kube := kfake.NewClientBuilder().WithScheme(s).WithObjects(template).Build()

	document := &v1alpha1.Envelope{
		ObjectMeta: metav1.ObjectMeta{Name: "nda", Namespace: "team-a"},
		Spec: v1alpha1.EnvelopeSpec{ForProvider: v1alpha1.EnvelopeParameters{
			Title:    "NDA",
			Type:     "DOCUMENT",
			Template: &v1alpha1.EnvelopeTemplate{IDRef: &xpv2.NamespacedReference{Name: "nda-template"}},
		}},
	}
	if err := document.ResolveReferences(t.Context(), kube); err != nil {
		t.Fatal(err)
	}
	if got := document.Spec.ForProvider.Template.ID; got == nil || *got != "env_tpl" {
		t.Errorf("template.id = %v, want %q", got, "env_tpl")
	}
}
