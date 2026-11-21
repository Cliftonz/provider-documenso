// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopeitem

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/Cliftonz/provider-documenso/apis/envelopeitem/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/controller/kit"
)

func Setup(mgr ctrl.Manager, o controller.Options) error {
	return kit.Setup(mgr, o, v1alpha1.EnvelopeItemGroupVersionKind, &v1alpha1.EnvelopeItem{}, &v1alpha1.EnvelopeItemList{}, newExternal(mgr.GetClient()))
}

func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	return kit.SetupGated(mgr, o, v1alpha1.EnvelopeItemGroupVersionKind, &v1alpha1.EnvelopeItem{}, &v1alpha1.EnvelopeItemList{}, newExternal(mgr.GetClient()))
}

func newExternal(kube client.Client) kit.NewExternal[*v1alpha1.EnvelopeItem] {
	return func(c *documenso.ClientWithResponses) managed.TypedExternalClient[*v1alpha1.EnvelopeItem] {
		return &external{kube: kube, client: c}
	}
}
