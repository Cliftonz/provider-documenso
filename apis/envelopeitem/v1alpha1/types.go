// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

// +kubebuilder:validation:XValidation:rule="has(self.envelopeId) || has(self.envelopeIdRef) || has(self.envelopeIdSelector)",message="at least one of envelopeId, envelopeIdRef, envelopeIdSelector is required"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.envelopeId) || (has(self.envelopeId) && self.envelopeId == oldSelf.envelopeId)",message="envelopeId is immutable"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.fileSecretRef) || (has(self.fileSecretRef) && self.fileSecretRef == oldSelf.fileSecretRef)",message="fileSecretRef is immutable"
type EnvelopeItemParameters struct {
	// EnvelopeID is the id of the template envelope holding the item. It cannot be changed.
	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1.Envelope
	// +optional
	EnvelopeID string `json:"envelopeId,omitempty"`

	// +optional
	EnvelopeIDRef *xpv2.NamespacedReference `json:"envelopeIdRef,omitempty"`

	// +optional
	EnvelopeIDSelector *xpv2.NamespacedSelector `json:"envelopeIdSelector,omitempty"`

	// FileSecretRef selects a key, in a Secret in the item's namespace, holding the PDF.
	// The PDF is uploaded once at creation, named after the key; later changes to the Secret are ignored.
	// It cannot be changed.
	FileSecretRef xpv2.LocalSecretKeySelector `json:"fileSecretRef"`

	// Title is late-initialized from the remote item when omitted.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	// +optional
	Title *string `json:"title,omitempty"`

	// Order is late-initialized from the remote item when omitted.
	// +kubebuilder:validation:Minimum=1
	// +optional
	Order *int `json:"order,omitempty"`
}

type EnvelopeItemObservation struct {
	ID             string `json:"id,omitempty"`
	EnvelopeID     string `json:"envelopeId,omitempty"`
	Title          string `json:"title,omitempty"`
	Order          int    `json:"order,omitempty"`
	DocumentDataID string `json:"documentDataId,omitempty"`
}

type EnvelopeItemSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              EnvelopeItemParameters `json:"forProvider"`
}

type EnvelopeItemStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 EnvelopeItemObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// An EnvelopeItem is a PDF uploaded into a Documenso template envelope.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,documenso}
type EnvelopeItem struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EnvelopeItemSpec   `json:"spec"`
	Status EnvelopeItemStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type EnvelopeItemList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EnvelopeItem `json:"items"`
}
