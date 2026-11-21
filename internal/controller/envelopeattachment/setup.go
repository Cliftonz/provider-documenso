// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopeattachment

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/Cliftonz/provider-documenso/apis/envelopeattachment/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/controller/kit"
)

func Setup(mgr ctrl.Manager, o controller.Options) error {
	return kit.Setup(mgr, o, v1alpha1.EnvelopeAttachmentGroupVersionKind, &v1alpha1.EnvelopeAttachment{}, &v1alpha1.EnvelopeAttachmentList{}, newExternal)
}

func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	return kit.SetupGated(mgr, o, v1alpha1.EnvelopeAttachmentGroupVersionKind, &v1alpha1.EnvelopeAttachment{}, &v1alpha1.EnvelopeAttachmentList{}, newExternal)
}

func newExternal(c *documenso.ClientWithResponses) managed.TypedExternalClient[*v1alpha1.EnvelopeAttachment] {
	return &external{client: c}
}
