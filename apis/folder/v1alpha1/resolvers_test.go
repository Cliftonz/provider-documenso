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

	"github.com/Cliftonz/provider-documenso/apis/folder/v1alpha1"
)

const parentFolderID = "fld_parent"

func TestResolveParentIDFromParentFolderExternalName(t *testing.T) {
	s := runtime.NewScheme()
	if err := v1alpha1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	parent := &v1alpha1.Folder{ObjectMeta: metav1.ObjectMeta{Name: "contracts", Namespace: "team-a"}}
	meta.SetExternalName(parent, parentFolderID)
	kube := kfake.NewClientBuilder().WithScheme(s).WithObjects(parent).Build()

	child := &v1alpha1.Folder{
		ObjectMeta: metav1.ObjectMeta{Name: "signed", Namespace: "team-a"},
		Spec: v1alpha1.FolderSpec{ForProvider: v1alpha1.FolderParameters{
			Name:        "Signed",
			ParentIDRef: &xpv2.NamespacedReference{Name: "contracts"},
		}},
	}
	if err := child.ResolveReferences(t.Context(), kube); err != nil {
		t.Fatal(err)
	}
	if got := child.Spec.ForProvider.ParentID; got == nil || *got != parentFolderID {
		t.Errorf("parentId = %v, want %q", got, parentFolderID)
	}
}
