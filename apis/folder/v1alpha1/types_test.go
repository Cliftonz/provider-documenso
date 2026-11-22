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

	"github.com/Cliftonz/provider-documenso/apis/folder/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/testkit"
)

func apiServer(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "folder.documenso.m.clifton.quest_folders.yaml")},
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

func folder(name string, p v1alpha1.FolderParameters) *v1alpha1.Folder {
	return &v1alpha1.Folder{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.FolderSpec{ForProvider: p},
	}
}

func TestFolderValidation(t *testing.T) {
	kube := apiServer(t)

	t.Run("type is immutable", func(t *testing.T) {
		f := folder("immutable-type", v1alpha1.FolderParameters{Name: "Contracts", Type: testkit.Ptr("DOCUMENT")})
		if err := kube.Create(t.Context(), f); err != nil {
			t.Fatal(err)
		}
		f.Spec.ForProvider.Type = testkit.Ptr("TEMPLATE")
		err := kube.Update(t.Context(), f)
		if err == nil || !strings.Contains(err.Error(), "type is immutable") {
			t.Errorf("update error = %v, want type is immutable", err)
		}
	})

	t.Run("type cannot be removed once set", func(t *testing.T) {
		f := folder("removed-type", v1alpha1.FolderParameters{Name: "Contracts", Type: testkit.Ptr("DOCUMENT")})
		if err := kube.Create(t.Context(), f); err != nil {
			t.Fatal(err)
		}
		f.Spec.ForProvider.Type = nil
		err := kube.Update(t.Context(), f)
		if err == nil || !strings.Contains(err.Error(), "type is immutable") {
			t.Errorf("update error = %v, want type is immutable", err)
		}
	})

	t.Run("type may be set when it was absent", func(t *testing.T) {
		f := folder("late-type", v1alpha1.FolderParameters{Name: "Contracts"})
		if err := kube.Create(t.Context(), f); err != nil {
			t.Fatal(err)
		}
		f.Spec.ForProvider.Type = testkit.Ptr("DOCUMENT")
		if err := kube.Update(t.Context(), f); err != nil {
			t.Errorf("update error = %v, want none", err)
		}
	})

	t.Run("type must be DOCUMENT or TEMPLATE", func(t *testing.T) {
		err := kube.Create(t.Context(), folder("bad-type", v1alpha1.FolderParameters{Name: "Contracts", Type: testkit.Ptr("ENVELOPE")}))
		if err == nil || !strings.Contains(err.Error(), `Unsupported value: "ENVELOPE"`) {
			t.Errorf("create error = %v, want unsupported type", err)
		}
	})

	t.Run("visibility must be a known visibility", func(t *testing.T) {
		err := kube.Create(t.Context(), folder("bad-visibility", v1alpha1.FolderParameters{Name: "Contracts", Visibility: testkit.Ptr("NOBODY")}))
		if err == nil || !strings.Contains(err.Error(), `Unsupported value: "NOBODY"`) {
			t.Errorf("create error = %v, want unsupported visibility", err)
		}
	})

	t.Run("name shorter than 2 characters is rejected", func(t *testing.T) {
		err := kube.Create(t.Context(), folder("short-name", v1alpha1.FolderParameters{Name: "C"}))
		if err == nil || !strings.Contains(err.Error(), "should be at least 2 chars long") {
			t.Errorf("create error = %v, want name too short", err)
		}
	})

	t.Run("name longer than 100 characters is rejected", func(t *testing.T) {
		err := kube.Create(t.Context(), folder("long-name", v1alpha1.FolderParameters{Name: strings.Repeat("c", 101)}))
		if err == nil || !strings.Contains(err.Error(), "may not be more than 100 bytes") {
			t.Errorf("create error = %v, want name too long", err)
		}
	})

	t.Run("a fully specified folder is accepted", func(t *testing.T) {
		f := folder("valid", v1alpha1.FolderParameters{
			Name:       "Contracts",
			ParentID:   testkit.Ptr(parentFolderID),
			Type:       testkit.Ptr("TEMPLATE"),
			Visibility: testkit.Ptr("MANAGER_AND_ABOVE"),
			Pinned:     testkit.Ptr(true),
		})
		if err := kube.Create(t.Context(), f); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})
}
