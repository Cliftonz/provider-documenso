// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package apis

import (
	"k8s.io/apimachinery/pkg/runtime"

	envelopev1alpha1 "github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
	envelopeattachmentv1alpha1 "github.com/Cliftonz/provider-documenso/apis/envelopeattachment/v1alpha1"
	envelopefieldv1alpha1 "github.com/Cliftonz/provider-documenso/apis/envelopefield/v1alpha1"
	envelopeitemv1alpha1 "github.com/Cliftonz/provider-documenso/apis/envelopeitem/v1alpha1"
	enveloperecipientv1alpha1 "github.com/Cliftonz/provider-documenso/apis/enveloperecipient/v1alpha1"
	folderv1alpha1 "github.com/Cliftonz/provider-documenso/apis/folder/v1alpha1"
	"github.com/Cliftonz/provider-documenso/apis/v1beta1"
)

var schemeBuilder = runtime.SchemeBuilder{
	v1beta1.SchemeBuilder.AddToScheme,
	folderv1alpha1.SchemeBuilder.AddToScheme,
	envelopev1alpha1.SchemeBuilder.AddToScheme,
	enveloperecipientv1alpha1.SchemeBuilder.AddToScheme,
	envelopeattachmentv1alpha1.SchemeBuilder.AddToScheme,
	envelopeitemv1alpha1.SchemeBuilder.AddToScheme,
	envelopefieldv1alpha1.SchemeBuilder.AddToScheme,
}

var AddToScheme = schemeBuilder.AddToScheme
