// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

// +kubebuilder:validation:XValidation:rule="has(self.envelopeId) || has(self.envelopeIdRef) || has(self.envelopeIdSelector)",message="one of envelopeId, envelopeIdRef or envelopeIdSelector is required"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.envelopeId) || (has(self.envelopeId) && self.envelopeId == oldSelf.envelopeId)",message="envelopeId is immutable"
type EnvelopeAttachmentParameters struct {
	// EnvelopeID is the id of the envelope the attachment belongs to.
	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1.Envelope
	// +optional
	EnvelopeID string `json:"envelopeId,omitempty"`

	// +optional
	EnvelopeIDRef *xpv2.NamespacedReference `json:"envelopeIdRef,omitempty"`

	// +optional
	EnvelopeIDSelector *xpv2.NamespacedSelector `json:"envelopeIdSelector,omitempty"`

	// +kubebuilder:validation:MinLength=1
	Label string `json:"label"`

	// +kubebuilder:validation:Format=uri
	URL string `json:"url"`
}

type EnvelopeAttachmentObservation struct {
	ID         string `json:"id,omitempty"`
	EnvelopeID string `json:"envelopeId,omitempty"`
	Type       string `json:"type,omitempty"`
	Label      string `json:"label,omitempty"`
	URL        string `json:"url,omitempty"`
}

type EnvelopeAttachmentSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              EnvelopeAttachmentParameters `json:"forProvider"`
}

type EnvelopeAttachmentStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 EnvelopeAttachmentObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// An EnvelopeAttachment is a link attached to a Documenso envelope.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,documenso}
type EnvelopeAttachment struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EnvelopeAttachmentSpec   `json:"spec"`
	Status EnvelopeAttachmentStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type EnvelopeAttachmentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EnvelopeAttachment `json:"items"`
}
