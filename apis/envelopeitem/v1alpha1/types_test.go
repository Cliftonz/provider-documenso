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
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/Cliftonz/provider-documenso/apis/envelopeitem/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/testkit"
)

func apiServer(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "envelopeitem.documenso.m.clifton.quest_envelopeitems.yaml")},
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

func pdfRef(name, key string) xpv2.LocalSecretKeySelector {
	return xpv2.LocalSecretKeySelector{LocalSecretReference: xpv2.LocalSecretReference{Name: name}, Key: key}
}

func validParams() v1alpha1.EnvelopeItemParameters {
	return v1alpha1.EnvelopeItemParameters{EnvelopeID: ndaEnvelopeID, FileSecretRef: pdfRef("nda-pdf", "nda.pdf")}
}

func item(name string, p v1alpha1.EnvelopeItemParameters) *v1alpha1.EnvelopeItem {
	return &v1alpha1.EnvelopeItem{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.EnvelopeItemSpec{ForProvider: p},
	}
}

func TestEnvelopeItemValidation(t *testing.T) {
	kube := apiServer(t)

	with := func(edit func(*v1alpha1.EnvelopeItemParameters)) v1alpha1.EnvelopeItemParameters {
		p := validParams()
		edit(&p)
		return p
	}
	rejected := map[string]struct {
		params v1alpha1.EnvelopeItemParameters
		want   string
	}{
		"no-envelope": {
			params: with(func(p *v1alpha1.EnvelopeItemParameters) { p.EnvelopeID = "" }),
			want:   "at least one of envelopeId, envelopeIdRef, envelopeIdSelector is required",
		},
		"empty-title": {
			params: with(func(p *v1alpha1.EnvelopeItemParameters) { p.Title = testkit.Ptr("") }),
			want:   "spec.forProvider.title: Invalid value",
		},
		"long-title": {
			params: with(func(p *v1alpha1.EnvelopeItemParameters) { p.Title = testkit.Ptr(strings.Repeat("t", 256)) }),
			want:   "spec.forProvider.title: Too long",
		},
		"order-zero": {
			params: with(func(p *v1alpha1.EnvelopeItemParameters) { p.Order = testkit.Ptr(0) }),
			want:   "spec.forProvider.order: Invalid value",
		},
	}
	for name, tc := range rejected {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), item(name, tc.params))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("create error = %v, want it to contain %q", err, tc.want)
			}
		})
	}

	t.Run("an envelopeIdRef alone is accepted", func(t *testing.T) {
		p := with(func(p *v1alpha1.EnvelopeItemParameters) {
			p.EnvelopeID = ""
			p.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
		})
		if err := kube.Create(t.Context(), item("by-ref", p)); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	t.Run("a fully specified item at the limits is accepted", func(t *testing.T) {
		p := with(func(p *v1alpha1.EnvelopeItemParameters) {
			p.Title = testkit.Ptr(strings.Repeat("t", 255))
			p.Order = testkit.Ptr(1)
		})
		if err := kube.Create(t.Context(), item("valid", p)); err != nil {
			t.Errorf("create error = %v, want none", err)
		}
	})

	immutable := map[string]struct {
		edit func(*v1alpha1.EnvelopeItemParameters)
		want string
	}{
		"envelopeId":    {edit: func(p *v1alpha1.EnvelopeItemParameters) { p.EnvelopeID = "envelope_other" }, want: "envelopeId is immutable"},
		"fileSecretRef": {edit: func(p *v1alpha1.EnvelopeItemParameters) { p.FileSecretRef = pdfRef("nda-pdf", "nda-v2.pdf") }, want: "fileSecretRef is immutable"},
	}
	for field, tc := range immutable {
		t.Run(field+" is immutable", func(t *testing.T) {
			cr := item("immutable-"+strings.ToLower(field), validParams())
			if err := kube.Create(t.Context(), cr); err != nil {
				t.Fatal(err)
			}
			tc.edit(&cr.Spec.ForProvider)
			err := kube.Update(t.Context(), cr)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("update error = %v, want it to contain %q", err, tc.want)
			}
		})
	}

	removals := map[string]struct {
		patch string
		want  string
	}{
		"envelopeId":    {patch: `{"spec":{"forProvider":{"envelopeId":null,"envelopeIdRef":{"name":"nda"}}}}`, want: "envelopeId is immutable"},
		"fileSecretRef": {patch: `{"spec":{"forProvider":{"fileSecretRef":null}}}`, want: "spec.forProvider.fileSecretRef: Required value"},
	}
	for field, tc := range removals {
		t.Run(field+" cannot be removed", func(t *testing.T) {
			cr := item("remove-"+strings.ToLower(field), validParams())
			if err := kube.Create(t.Context(), cr); err != nil {
				t.Fatal(err)
			}
			err := kube.Patch(t.Context(), cr, client.RawPatch(types.MergePatchType, []byte(tc.patch)))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("patch error = %v, want it to contain %q", err, tc.want)
			}
		})
	}

	t.Run("title and order can change", func(t *testing.T) {
		cr := item("mutable", validParams())
		if err := kube.Create(t.Context(), cr); err != nil {
			t.Fatal(err)
		}
		cr.Spec.ForProvider.Title = testkit.Ptr("Renamed")
		cr.Spec.ForProvider.Order = testkit.Ptr(2)
		if err := kube.Update(t.Context(), cr); err != nil {
			t.Errorf("update error = %v, want none", err)
		}
	})
}
