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

	"github.com/Cliftonz/provider-documenso/apis/enveloperecipient/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/testkit"
)

func apiServer(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "enveloperecipient.documenso.m.clifton.quest_enveloperecipients.yaml")},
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

func recipient(name string, p v1alpha1.EnvelopeRecipientParameters) *v1alpha1.EnvelopeRecipient {
	return &v1alpha1.EnvelopeRecipient{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.EnvelopeRecipientSpec{ForProvider: p},
	}
}

func signer() v1alpha1.EnvelopeRecipientParameters {
	return v1alpha1.EnvelopeRecipientParameters{EnvelopeID: ndaEnvelopeID, Email: "signer@example.com", Name: "Signer", Role: "SIGNER"}
}

func with(edit func(*v1alpha1.EnvelopeRecipientParameters)) v1alpha1.EnvelopeRecipientParameters {
	p := signer()
	edit(&p)
	return p
}

func TestEnvelopeRecipientValidation(t *testing.T) {
	kube := apiServer(t)

	rejected := map[string]struct {
		params v1alpha1.EnvelopeRecipientParameters
		want   string
	}{
		"no-envelope": {
			params: with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.EnvelopeID = "" }),
			want:   "at least one of envelopeId, envelopeIdRef, envelopeIdSelector",
		},
		"bad-role": {
			params: with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.Role = "OWNER" }),
			want:   `Unsupported value: "OWNER"`,
		},
		"bad-access-auth": {
			params: with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.AccessAuth = []string{"PASSKEY"} }),
			want:   `Unsupported value: "PASSKEY"`,
		},
		"bad-action-auth": {
			params: with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.ActionAuth = []string{"NONE"} }),
			want:   `Unsupported value: "NONE"`,
		},
		"empty-name": {
			params: with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.Name = "" }),
			want:   "spec.forProvider.name: Invalid value",
		},
		"long-name": {
			params: with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.Name = strings.Repeat("n", 256) }),
			want:   "spec.forProvider.name: Too long",
		},
		"long-email": {
			params: with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.Email = strings.Repeat("e", 243) + "@example.com" }),
			want:   "spec.forProvider.email: Too long",
		},
		"negative-signing-order": {
			params: with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.SigningOrder = testkit.Ptr(-1) }),
			want:   "spec.forProvider.signingOrder: Invalid value",
		},
	}
	for name, tc := range rejected {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), recipient(name, tc.params))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("create error = %v, want it to contain %q", err, tc.want)
			}
		})
	}

	accepted := map[string]v1alpha1.EnvelopeRecipientParameters{
		"limits-inclusive": with(func(p *v1alpha1.EnvelopeRecipientParameters) {
			p.Name = strings.Repeat("n", 255)
			p.Email = strings.Repeat("e", 242) + "@example.com"
			p.SigningOrder = testkit.Ptr(0)
		}),
		"placeholder-email": with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.Email = "" }),
		"envelope-ref": with(func(p *v1alpha1.EnvelopeRecipientParameters) {
			p.EnvelopeID = ""
			p.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
		}),
		"envelope-selector": with(func(p *v1alpha1.EnvelopeRecipientParameters) {
			p.EnvelopeID = ""
			p.EnvelopeIDSelector = &xpv2.NamespacedSelector{MatchLabels: map[string]string{"app": "nda"}}
		}),
		"fully-specified": with(func(p *v1alpha1.EnvelopeRecipientParameters) {
			p.Role = "APPROVER"
			p.SigningOrder = testkit.Ptr(3)
			p.AccessAuth = []string{"ACCOUNT", "TWO_FACTOR_AUTH"}
			p.ActionAuth = []string{"ACCOUNT", "PASSKEY", "TWO_FACTOR_AUTH", "PASSWORD", "EXPLICIT_NONE"}
		}),
	}
	for name, p := range accepted {
		t.Run(name, func(t *testing.T) {
			if err := kube.Create(t.Context(), recipient(name, p)); err != nil {
				t.Errorf("create error = %v, want none", err)
			}
		})
	}

	t.Run("the remaining documented roles are accepted", func(t *testing.T) {
		for _, role := range []string{"CC", "VIEWER", "ASSISTANT"} {
			r := recipient("role-"+strings.ToLower(role), with(func(p *v1alpha1.EnvelopeRecipientParameters) { p.Role = role }))
			if err := kube.Create(t.Context(), r); err != nil {
				t.Errorf("role %q: create error = %v, want none", role, err)
			}
		}
	})

	immutable := map[string]func(*v1alpha1.EnvelopeRecipientParameters){
		"change-envelope": func(p *v1alpha1.EnvelopeRecipientParameters) { p.EnvelopeID = "envelope_other" },
		"remove-envelope": func(p *v1alpha1.EnvelopeRecipientParameters) {
			p.EnvelopeID = ""
			p.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
		},
	}
	for name, edit := range immutable {
		t.Run(name, func(t *testing.T) {
			r := recipient(name, signer())
			if err := kube.Create(t.Context(), r); err != nil {
				t.Fatal(err)
			}
			edit(&r.Spec.ForProvider)
			err := kube.Update(t.Context(), r)
			if err == nil || !strings.Contains(err.Error(), "envelopeId is immutable") {
				t.Errorf("update error = %v, want it to contain %q", err, "envelopeId is immutable")
			}
		})
	}

	allowed := map[string]struct {
		created v1alpha1.EnvelopeRecipientParameters
		edit    func(*v1alpha1.EnvelopeRecipientParameters)
	}{
		"resolve-envelope": {
			created: with(func(p *v1alpha1.EnvelopeRecipientParameters) {
				p.EnvelopeID = ""
				p.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
			}),
			edit: func(p *v1alpha1.EnvelopeRecipientParameters) { p.EnvelopeID = ndaEnvelopeID },
		},
		"keep-envelope": {
			created: signer(),
			edit:    func(p *v1alpha1.EnvelopeRecipientParameters) { p.Name = "Renamed" },
		},
	}
	for name, tc := range allowed {
		t.Run(name, func(t *testing.T) {
			r := recipient(name, tc.created)
			if err := kube.Create(t.Context(), r); err != nil {
				t.Fatal(err)
			}
			tc.edit(&r.Spec.ForProvider)
			if err := kube.Update(t.Context(), r); err != nil {
				t.Errorf("update error = %v, want none", err)
			}
		})
	}
}
