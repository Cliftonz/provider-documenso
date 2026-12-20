// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
)

// +kubebuilder:validation:XValidation:rule="self.type != 'DOCUMENT' || !has(self.templateType)",message="templateType applies only to templates"
// +kubebuilder:validation:XValidation:rule="self.type != 'TEMPLATE' || !has(self.distribute) || !self.distribute",message="distribute applies only to documents"
// +kubebuilder:validation:XValidation:rule="self.type == 'DOCUMENT' || !has(self.template)",message="template applies only to documents"
// +kubebuilder:validation:XValidation:rule="has(self.template) == has(oldSelf.template)",message="template cannot be added or removed"
// +kubebuilder:validation:XValidation:rule="self.type != 'TEMPLATE' || !has(self.cancel) || !self.cancel",message="cancel applies only to documents"
// +kubebuilder:validation:XValidation:rule="!has(self.cancelReason) || (has(self.cancel) && self.cancel)",message="cancelReason requires cancel"
// +kubebuilder:validation:XValidation:rule="self.type != 'TEMPLATE' || !has(self.redistribute)",message="redistribute applies only to documents"
// +kubebuilder:validation:XValidation:rule="!has(self.redistribute) || !has(self.cancel) || !self.cancel",message="redistribute and cancel cannot both be set"
type EnvelopeParameters struct {
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=255
	Title string `json:"title"`

	// +kubebuilder:validation:Enum=DOCUMENT;TEMPLATE
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="type is immutable"
	// +kubebuilder:default=TEMPLATE
	// +optional
	Type string `json:"type,omitempty"`

	// ExternalID is late-initialized from the remote envelope when omitted.
	// +kubebuilder:validation:MaxLength=255
	// +optional
	ExternalID *string `json:"externalId,omitempty"`

	// Visibility is late-initialized from the remote envelope when omitted.
	// +kubebuilder:validation:Enum=EVERYONE;MANAGER_AND_ABOVE;ADMIN
	// +optional
	Visibility *string `json:"visibility,omitempty"`

	// GlobalAccessAuth is late-initialized from the remote envelope when omitted.
	// +kubebuilder:validation:items:Enum=ACCOUNT;TWO_FACTOR_AUTH
	// +optional
	GlobalAccessAuth []string `json:"globalAccessAuth,omitempty"`

	// GlobalActionAuth is late-initialized from the remote envelope when omitted.
	// +kubebuilder:validation:items:Enum=ACCOUNT;PASSKEY;TWO_FACTOR_AUTH;PASSWORD
	// +optional
	GlobalActionAuth []string `json:"globalActionAuth,omitempty"`

	// FolderID is the id of the folder holding the envelope. Omitting it places the envelope at the root.
	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-documenso/apis/folder/v1alpha1.Folder
	// +optional
	FolderID *string `json:"folderId,omitempty"`

	// +optional
	FolderIDRef *xpv2.NamespacedReference `json:"folderIdRef,omitempty"`

	// +optional
	FolderIDSelector *xpv2.NamespacedSelector `json:"folderIdSelector,omitempty"`

	// TemplateType is applied after creation and late-initialized from the remote envelope when omitted.
	// +kubebuilder:validation:Enum=PUBLIC;PRIVATE;ORGANISATION
	// +optional
	TemplateType *string `json:"templateType,omitempty"`

	// Meta fields are each late-initialized from the remote envelope when omitted.
	// +optional
	Meta *EnvelopeMeta `json:"meta,omitempty"`

	// Distribute sends a draft document to its recipients once; nothing is sent after the document leaves DRAFT.
	// +optional
	Distribute *bool `json:"distribute,omitempty"`

	// Template creates the document from a template envelope; it is used only at creation.
	// +optional
	Template *EnvelopeTemplate `json:"template,omitempty"`

	// Cancel cancels a pending document once; nothing happens while the document is not PENDING.
	// +optional
	Cancel *bool `json:"cancel,omitempty"`

	// CancelReason is sent with the cancellation.
	// +optional
	CancelReason *string `json:"cancelReason,omitempty"`

	// Redistribute is a token; each new value resends a pending document once to recipients who have not signed; nothing is sent while the document is not PENDING. Set it after the document has been sent; a token present when a template copy is created with distribute true, or when a document is sent outside the provider, resends once.
	// +kubebuilder:validation:MinLength=1
	// +optional
	Redistribute *string `json:"redistribute,omitempty"`
}

// +kubebuilder:validation:XValidation:rule="has(self.id) || has(self.idRef) || has(self.idSelector)",message="one of id, idRef or idSelector is required"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.id) || (has(self.id) && self.id == oldSelf.id)",message="id is immutable"
// +kubebuilder:validation:XValidation:rule="has(self.recipients) == has(oldSelf.recipients) && (!has(self.recipients) || self.recipients == oldSelf.recipients)",message="recipients are immutable"
type EnvelopeTemplate struct {
	// ID is the id of the template envelope to create the document from.
	// +crossplane:generate:reference:type=Envelope
	// +optional
	ID *string `json:"id,omitempty"`

	// +optional
	IDRef *xpv2.NamespacedReference `json:"idRef,omitempty"`

	// +optional
	IDSelector *xpv2.NamespacedSelector `json:"idSelector,omitempty"`

	// Recipients fill the template recipients with matching ids.
	// +optional
	Recipients []TemplateRecipient `json:"recipients,omitempty"`
}

// A TemplateRecipient sets the email, name and signing order of one template recipient in the copy.
type TemplateRecipient struct {
	// ID is the recipient id inside the template whose copy receives these values.
	ID int `json:"id"`

	// +kubebuilder:validation:MaxLength=254
	Email string `json:"email"`

	// +kubebuilder:validation:MaxLength=255
	// +optional
	Name *string `json:"name,omitempty"`

	// +kubebuilder:validation:Minimum=0
	// +optional
	SigningOrder *int `json:"signingOrder,omitempty"`
}

type EnvelopeMeta struct {
	// +kubebuilder:validation:MaxLength=254
	// +optional
	Subject *string `json:"subject,omitempty"`

	// +kubebuilder:validation:MaxLength=5000
	// +optional
	Message *string `json:"message,omitempty"`

	// +optional
	Timezone *string `json:"timezone,omitempty"`

	// +kubebuilder:validation:Enum="yyyy-MM-dd hh:mm a";"yyyy-MM-dd";"dd/MM/yyyy";"dd-MM-yyyy";"MM/dd/yyyy";"yy-MM-dd";"MMMM dd, yyyy";"EEEE, MMMM dd, yyyy";"dd/MM/yyyy hh:mm a";"dd/MM/yyyy HH:mm";"dd-MM-yyyy hh:mm a";"dd-MM-yyyy HH:mm";"MM/dd/yyyy hh:mm a";"MM/dd/yyyy HH:mm";"dd.MM.yyyy";"dd.MM.yyyy HH:mm";"yyyy-MM-dd HH:mm";"yy-MM-dd hh:mm a";"yy-MM-dd HH:mm";"yyyy-MM-dd HH:mm:ss";"MMMM dd, yyyy hh:mm a";"MMMM dd, yyyy HH:mm";"EEEE, MMMM dd, yyyy hh:mm a";"EEEE, MMMM dd, yyyy HH:mm";"yyyy-MM-dd'T'HH:mm:ss.SSSXXX"
	// +optional
	DateFormat *string `json:"dateFormat,omitempty"`

	// +kubebuilder:validation:Enum=EMAIL;NONE
	// +optional
	DistributionMethod *string `json:"distributionMethod,omitempty"`

	// +kubebuilder:validation:Enum=PARALLEL;SEQUENTIAL
	// +optional
	SigningOrder *string `json:"signingOrder,omitempty"`

	// +optional
	AllowDictateNextSigner *bool `json:"allowDictateNextSigner,omitempty"`

	// +optional
	RedirectURL *string `json:"redirectUrl,omitempty"`

	// +kubebuilder:validation:Enum=de;en;fr;es;it;nl;pl;pt-BR;ja;ko;zh
	// +optional
	Language *string `json:"language,omitempty"`

	// +optional
	TypedSignatureEnabled *bool `json:"typedSignatureEnabled,omitempty"`

	// +optional
	UploadSignatureEnabled *bool `json:"uploadSignatureEnabled,omitempty"`

	// +optional
	DrawSignatureEnabled *bool `json:"drawSignatureEnabled,omitempty"`

	// +optional
	EmailID *string `json:"emailId,omitempty"`

	// +optional
	EmailReplyTo *string `json:"emailReplyTo,omitempty"`

	// +optional
	EmailSettings *EnvelopeEmailSettings `json:"emailSettings,omitempty"`
}

type EnvelopeEmailSettings struct {
	// +optional
	RecipientSigningRequest *bool `json:"recipientSigningRequest,omitempty"`
	// +optional
	RecipientRemoved *bool `json:"recipientRemoved,omitempty"`
	// +optional
	RecipientSigned *bool `json:"recipientSigned,omitempty"`
	// +optional
	DocumentPending *bool `json:"documentPending,omitempty"`
	// +optional
	DocumentCompleted *bool `json:"documentCompleted,omitempty"`
	// +optional
	DocumentDeleted *bool `json:"documentDeleted,omitempty"`
	// +optional
	OwnerDocumentCompleted *bool `json:"ownerDocumentCompleted,omitempty"`
	// +optional
	OwnerRecipientExpired *bool `json:"ownerRecipientExpired,omitempty"`
	// +optional
	OwnerDocumentCreated *bool `json:"ownerDocumentCreated,omitempty"`
}

type EnvelopeAuthOptions struct {
	GlobalAccessAuth []string `json:"globalAccessAuth,omitempty"`
	GlobalActionAuth []string `json:"globalActionAuth,omitempty"`
}

type EnvelopeDocumentMeta struct {
	ID                     string                 `json:"id,omitempty"`
	Subject                *string                `json:"subject,omitempty"`
	Message                *string                `json:"message,omitempty"`
	Timezone               *string                `json:"timezone,omitempty"`
	DateFormat             *string                `json:"dateFormat,omitempty"`
	DistributionMethod     string                 `json:"distributionMethod,omitempty"`
	SigningOrder           string                 `json:"signingOrder,omitempty"`
	AllowDictateNextSigner bool                   `json:"allowDictateNextSigner"`
	RedirectURL            *string                `json:"redirectUrl,omitempty"`
	Language               string                 `json:"language,omitempty"`
	TypedSignatureEnabled  bool                   `json:"typedSignatureEnabled"`
	UploadSignatureEnabled bool                   `json:"uploadSignatureEnabled"`
	DrawSignatureEnabled   bool                   `json:"drawSignatureEnabled"`
	EmailID                *string                `json:"emailId,omitempty"`
	EmailReplyTo           *string                `json:"emailReplyTo,omitempty"`
	EmailSettings          *EnvelopeEmailSettings `json:"emailSettings,omitempty"`
}

type EnvelopeObservation struct {
	ID                string               `json:"id,omitempty"`
	SecondaryID       string               `json:"secondaryId,omitempty"`
	Type              string               `json:"type,omitempty"`
	Status            string               `json:"status,omitempty"`
	Source            string               `json:"source,omitempty"`
	Visibility        string               `json:"visibility,omitempty"`
	TemplateType      string               `json:"templateType,omitempty"`
	ExternalID        *string              `json:"externalId,omitempty"`
	Title             string               `json:"title,omitempty"`
	FolderID          *string              `json:"folderId,omitempty"`
	TemplateID        *int                 `json:"templateId,omitempty"`
	UserID            int                  `json:"userId,omitempty"`
	TeamID            int                  `json:"teamId,omitempty"`
	PublicTitle       string               `json:"publicTitle,omitempty"`
	PublicDescription string               `json:"publicDescription,omitempty"`
	CreatedAt         string               `json:"createdAt,omitempty"`
	UpdatedAt         string               `json:"updatedAt,omitempty"`
	CompletedAt       *string              `json:"completedAt,omitempty"`
	DeletedAt         *string              `json:"deletedAt,omitempty"`
	AuthOptions       EnvelopeAuthOptions  `json:"authOptions,omitempty"`
	DocumentMeta      EnvelopeDocumentMeta `json:"documentMeta,omitempty"`
}

type EnvelopeSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              EnvelopeParameters `json:"forProvider"`
}

type EnvelopeStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 EnvelopeObservation `json:"atProvider,omitempty"`
	Redistributed              string              `json:"redistributed,omitempty"`
}

// +kubebuilder:object:root=true

// An Envelope is a Documenso template or document envelope.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,documenso}
type Envelope struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EnvelopeSpec   `json:"spec"`
	Status EnvelopeStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type EnvelopeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Envelope `json:"items"`
}
