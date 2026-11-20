// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build envtest

package v1beta1_test

import (
	"context"
	"strings"
	"testing"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/Cliftonz/provider-documenso/apis/v1beta1"
)

func TestProviderConfigAdmission(t *testing.T) {
	env := &envtest.Environment{
		CRDDirectoryPaths: []string{
			"../../package/crds/documenso.m.clifton.quest_providerconfigs.yaml",
			"../../package/crds/documenso.m.clifton.quest_clusterproviderconfigs.yaml",
		},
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
	if err := v1beta1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	kube, err := client.New(cfg, client.Options{Scheme: s})
	if err != nil {
		t.Fatal(err)
	}

	secretRef := &xpv2.SecretKeySelector{
		SecretReference: xpv2.SecretReference{Name: "documenso", Namespace: "default"},
		Key:             "credentials",
	}
	specs := map[string]struct {
		spec    v1beta1.ProviderConfigSpec
		wantErr string
	}{
		"missing-secretref": {
			spec:    v1beta1.ProviderConfigSpec{Credentials: v1beta1.ProviderCredentials{Source: xpv2.CredentialsSourceSecret}},
			wantErr: "secretRef is required",
		},
		"unsupported-source": {
			spec: v1beta1.ProviderConfigSpec{Credentials: v1beta1.ProviderCredentials{
				Source:                    xpv2.CredentialsSourceEnvironment,
				CommonCredentialSelectors: xpv2.CommonCredentialSelectors{SecretRef: secretRef},
			}},
			wantErr: "Unsupported value",
		},
		"valid": {
			spec: v1beta1.ProviderConfigSpec{Credentials: v1beta1.ProviderCredentials{
				Source:                    xpv2.CredentialsSourceSecret,
				CommonCredentialSelectors: xpv2.CommonCredentialSelectors{SecretRef: secretRef},
			}},
		},
	}
	kinds := map[string]func(name string, spec v1beta1.ProviderConfigSpec) client.Object{
		"ProviderConfig": func(name string, spec v1beta1.ProviderConfigSpec) client.Object {
			return &v1beta1.ProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"}, Spec: spec}
		},
		"ClusterProviderConfig": func(name string, spec v1beta1.ProviderConfigSpec) client.Object {
			return &v1beta1.ClusterProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: spec}
		},
	}
	for kind, newObj := range kinds {
		for name, tc := range specs {
			t.Run(kind+"/"+name, func(t *testing.T) {
				err := kube.Create(context.Background(), newObj(name, tc.spec))
				if tc.wantErr == "" {
					if err != nil {
						t.Fatalf("Create() error = %v, want nil", err)
					}
					return
				}
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Create() error = %v, want %s", err, tc.wantErr)
				}
			})
		}
	}
}
