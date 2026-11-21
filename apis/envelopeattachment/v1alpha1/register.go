// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	"reflect"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	Group   = "envelopeattachment.documenso.m.clifton.quest"
	Version = "v1alpha1"
)

var (
	SchemeGroupVersion = schema.GroupVersion{Group: Group, Version: Version}
	SchemeBuilder      = runtime.NewSchemeBuilder()
)

var (
	EnvelopeAttachmentKind             = reflect.TypeOf(EnvelopeAttachment{}).Name()
	EnvelopeAttachmentGroupVersionKind = SchemeGroupVersion.WithKind(EnvelopeAttachmentKind)
)

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &EnvelopeAttachment{}, &EnvelopeAttachmentList{})
		metav1.AddToGroupVersion(s, SchemeGroupVersion)
		return nil
	})
}
