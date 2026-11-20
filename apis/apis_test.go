// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package apis_test

import (
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/Cliftonz/provider-documenso/apis"
)

func TestAddToSchemeRegistersConfigKinds(t *testing.T) {
	s := runtime.NewScheme()
	if err := apis.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"ProviderConfig", "ClusterProviderConfig", "ProviderConfigUsage"} {
		gvk := schema.GroupVersionKind{Group: "documenso.m.clifton.quest", Version: "v1beta1", Kind: kind}
		if !s.Recognizes(gvk) {
			t.Errorf("scheme does not recognize %s", gvk)
		}
	}
}
