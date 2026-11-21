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
type EnvelopeRecipientParameters struct {
	// EnvelopeID is the id of the template envelope the recipient belongs to. It cannot be changed once set.
	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1.Envelope
	// +optional
	EnvelopeID string `json:"envelopeId,omitempty"`

	// +optional
	EnvelopeIDRef *xpv2.NamespacedReference `json:"envelopeIdRef,omitempty"`

	// +optional
	EnvelopeIDSelector *xpv2.NamespacedSelector `json:"envelopeIdSelector,omitempty"`

	// Email of the recipient. The empty string makes a template placeholder.
	// +kubebuilder:validation:MaxLength=254
	Email string `json:"email"`

	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	Name string `json:"name"`

	// +kubebuilder:validation:Enum=CC;SIGNER;VIEWER;APPROVER;ASSISTANT
	Role string `json:"role"`

	// SigningOrder is late-initialized from the remote recipient when omitted.
	// +kubebuilder:validation:Minimum=0
	// +optional
	SigningOrder *int `json:"signingOrder,omitempty"`

	// AccessAuth is late-initialized from the remote recipient when omitted.
	// +kubebuilder:validation:items:Enum=ACCOUNT;TWO_FACTOR_AUTH
	// +optional
	AccessAuth []string `json:"accessAuth,omitempty"`

	// ActionAuth is late-initialized from the remote recipient when omitted.
	// +kubebuilder:validation:items:Enum=ACCOUNT;PASSKEY;TWO_FACTOR_AUTH;PASSWORD;EXPLICIT_NONE
	// +optional
	ActionAuth []string `json:"actionAuth,omitempty"`
}

type EnvelopeRecipientObservation struct {
	ID              int      `json:"id,omitempty"`
	EnvelopeID      string   `json:"envelopeId,omitempty"`
	Email           string   `json:"email,omitempty"`
	Name            string   `json:"name,omitempty"`
	Role            string   `json:"role,omitempty"`
	SigningOrder    *int     `json:"signingOrder,omitempty"`
	AccessAuth      []string `json:"accessAuth,omitempty"`
	ActionAuth      []string `json:"actionAuth,omitempty"`
	ReadStatus      string   `json:"readStatus,omitempty"`
	SigningStatus   string   `json:"signingStatus,omitempty"`
	SendStatus      string   `json:"sendStatus,omitempty"`
	SignedAt        *string  `json:"signedAt,omitempty"`
	ExpiresAt       *string  `json:"expiresAt,omitempty"`
	RejectionReason *string  `json:"rejectionReason,omitempty"`
	DocumentID      *int     `json:"documentId,omitempty"`
	TemplateID      *int     `json:"templateId,omitempty"`
}

type EnvelopeRecipientSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              EnvelopeRecipientParameters `json:"forProvider"`
}

type EnvelopeRecipientStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 EnvelopeRecipientObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// An EnvelopeRecipient is a recipient of a Documenso template envelope.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,documenso}
type EnvelopeRecipient struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EnvelopeRecipientSpec   `json:"spec"`
	Status EnvelopeRecipientStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type EnvelopeRecipientList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EnvelopeRecipient `json:"items"`
}
