// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

// +kubebuilder:validation:XValidation:rule="!has(oldSelf.type) || (has(self.type) && self.type == oldSelf.type)",message="type is immutable"
type FolderParameters struct {
	// +kubebuilder:validation:MinLength=2
	// +kubebuilder:validation:MaxLength=100
	Name string `json:"name"`

	// ParentID is the id of the parent folder. Omitting it places the folder at the root.
	// +crossplane:generate:reference:type=Folder
	// +optional
	ParentID *string `json:"parentId,omitempty"`

	// +optional
	ParentIDRef *xpv2.NamespacedReference `json:"parentIdRef,omitempty"`

	// +optional
	ParentIDSelector *xpv2.NamespacedSelector `json:"parentIdSelector,omitempty"`

	// Type of documents the folder holds. It cannot be changed once set and is late-initialized when omitted.
	// +kubebuilder:validation:Enum=DOCUMENT;TEMPLATE
	// +optional
	Type *string `json:"type,omitempty"`

	// Visibility is late-initialized from the remote folder when omitted.
	// +kubebuilder:validation:Enum=EVERYONE;MANAGER_AND_ABOVE;ADMIN
	// +optional
	Visibility *string `json:"visibility,omitempty"`

	// Pinned is late-initialized from the remote folder when omitted.
	// +optional
	Pinned *bool `json:"pinned,omitempty"`
}

type FolderObservation struct {
	ID         string  `json:"id,omitempty"`
	Name       string  `json:"name,omitempty"`
	ParentID   *string `json:"parentId,omitempty"`
	Type       string  `json:"type,omitempty"`
	Visibility string  `json:"visibility,omitempty"`
	Pinned     bool    `json:"pinned,omitempty"`
	UserID     int     `json:"userId,omitempty"`
	TeamID     int     `json:"teamId,omitempty"`
	CreatedAt  string  `json:"createdAt,omitempty"`
	UpdatedAt  string  `json:"updatedAt,omitempty"`
}

type FolderSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              FolderParameters `json:"forProvider"`
}

type FolderStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 FolderObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// A Folder is a Documenso folder that organizes documents or templates.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,documenso}
type Folder struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   FolderSpec   `json:"spec"`
	Status FolderStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type FolderList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Folder `json:"items"`
}
