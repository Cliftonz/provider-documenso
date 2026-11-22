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
// +kubebuilder:validation:XValidation:rule="has(self.recipientId) || has(self.recipientIdRef) || has(self.recipientIdSelector)",message="at least one of recipientId, recipientIdRef, recipientIdSelector is required"
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.recipientId) || (has(self.recipientId) && self.recipientId == oldSelf.recipientId)",message="recipientId is immutable"
// +kubebuilder:validation:XValidation:rule="self.type == oldSelf.type",message="type is immutable"
// +kubebuilder:validation:XValidation:rule="!has(self.fieldMeta) || self.type != 'FREE_SIGNATURE'",message="fieldMeta is not allowed for FREE_SIGNATURE"
// +kubebuilder:validation:XValidation:rule="(self.type != 'RADIO' && self.type != 'CHECKBOX') || !has(self.fieldMeta) || !has(self.fieldMeta.values) || self.fieldMeta.values.all(v, has(v.id) && has(v.checked))",message="RADIO and CHECKBOX values require id and checked"
// +kubebuilder:validation:XValidation:rule="self.type != 'SIGNATURE' || !has(self.fieldMeta) || !(has(self.fieldMeta.textAlign) || has(self.fieldMeta.verticalAlign) || has(self.fieldMeta.fontFamily) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.letterSpacing) || has(self.fieldMeta.lineHeight) || has(self.fieldMeta.text) || has(self.fieldMeta.value) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.direction) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue) || has(self.fieldMeta.values))",message="SIGNATURE fieldMeta does not support textAlign, verticalAlign, fontFamily, characterLimit, letterSpacing, lineHeight, text, value, defaultValue, direction, validationLength, validationRule, numberFormat, minValue, maxValue, values"
// +kubebuilder:validation:XValidation:rule="self.type != 'INITIALS' || !has(self.fieldMeta) || !(has(self.fieldMeta.verticalAlign) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.letterSpacing) || has(self.fieldMeta.lineHeight) || has(self.fieldMeta.text) || has(self.fieldMeta.value) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.direction) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue) || has(self.fieldMeta.values))",message="INITIALS fieldMeta does not support verticalAlign, characterLimit, letterSpacing, lineHeight, text, value, defaultValue, direction, validationLength, validationRule, numberFormat, minValue, maxValue, values"
// +kubebuilder:validation:XValidation:rule="self.type != 'NAME' || !has(self.fieldMeta) || !(has(self.fieldMeta.verticalAlign) || has(self.fieldMeta.fontFamily) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.letterSpacing) || has(self.fieldMeta.lineHeight) || has(self.fieldMeta.text) || has(self.fieldMeta.value) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.direction) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue) || has(self.fieldMeta.values))",message="NAME fieldMeta does not support verticalAlign, fontFamily, characterLimit, letterSpacing, lineHeight, text, value, defaultValue, direction, validationLength, validationRule, numberFormat, minValue, maxValue, values"
// +kubebuilder:validation:XValidation:rule="self.type != 'EMAIL' || !has(self.fieldMeta) || !(has(self.fieldMeta.verticalAlign) || has(self.fieldMeta.fontFamily) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.letterSpacing) || has(self.fieldMeta.lineHeight) || has(self.fieldMeta.text) || has(self.fieldMeta.value) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.direction) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue) || has(self.fieldMeta.values))",message="EMAIL fieldMeta does not support verticalAlign, fontFamily, characterLimit, letterSpacing, lineHeight, text, value, defaultValue, direction, validationLength, validationRule, numberFormat, minValue, maxValue, values"
// +kubebuilder:validation:XValidation:rule="self.type != 'DATE' || !has(self.fieldMeta) || !(has(self.fieldMeta.verticalAlign) || has(self.fieldMeta.fontFamily) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.letterSpacing) || has(self.fieldMeta.lineHeight) || has(self.fieldMeta.text) || has(self.fieldMeta.value) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.direction) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue) || has(self.fieldMeta.values))",message="DATE fieldMeta does not support verticalAlign, fontFamily, characterLimit, letterSpacing, lineHeight, text, value, defaultValue, direction, validationLength, validationRule, numberFormat, minValue, maxValue, values"
// +kubebuilder:validation:XValidation:rule="self.type != 'TEXT' || !has(self.fieldMeta) || !(has(self.fieldMeta.fontFamily) || has(self.fieldMeta.value) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.direction) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue) || has(self.fieldMeta.values))",message="TEXT fieldMeta does not support fontFamily, value, defaultValue, direction, validationLength, validationRule, numberFormat, minValue, maxValue, values"
// +kubebuilder:validation:XValidation:rule="self.type != 'NUMBER' || !has(self.fieldMeta) || !(has(self.fieldMeta.fontFamily) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.text) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.direction) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.values))",message="NUMBER fieldMeta does not support fontFamily, characterLimit, text, defaultValue, direction, validationLength, validationRule, values"
// +kubebuilder:validation:XValidation:rule="self.type != 'RADIO' || !has(self.fieldMeta) || !(has(self.fieldMeta.textAlign) || has(self.fieldMeta.verticalAlign) || has(self.fieldMeta.fontFamily) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.letterSpacing) || has(self.fieldMeta.lineHeight) || has(self.fieldMeta.text) || has(self.fieldMeta.value) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue))",message="RADIO fieldMeta does not support textAlign, verticalAlign, fontFamily, characterLimit, letterSpacing, lineHeight, text, value, defaultValue, validationLength, validationRule, numberFormat, minValue, maxValue"
// +kubebuilder:validation:XValidation:rule="self.type != 'CHECKBOX' || !has(self.fieldMeta) || !(has(self.fieldMeta.textAlign) || has(self.fieldMeta.verticalAlign) || has(self.fieldMeta.fontFamily) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.letterSpacing) || has(self.fieldMeta.lineHeight) || has(self.fieldMeta.text) || has(self.fieldMeta.value) || has(self.fieldMeta.defaultValue) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue))",message="CHECKBOX fieldMeta does not support textAlign, verticalAlign, fontFamily, characterLimit, letterSpacing, lineHeight, text, value, defaultValue, numberFormat, minValue, maxValue"
// +kubebuilder:validation:XValidation:rule="self.type != 'DROPDOWN' || !has(self.fieldMeta) || !(has(self.fieldMeta.textAlign) || has(self.fieldMeta.verticalAlign) || has(self.fieldMeta.fontFamily) || has(self.fieldMeta.characterLimit) || has(self.fieldMeta.letterSpacing) || has(self.fieldMeta.lineHeight) || has(self.fieldMeta.text) || has(self.fieldMeta.value) || has(self.fieldMeta.direction) || has(self.fieldMeta.validationLength) || has(self.fieldMeta.validationRule) || has(self.fieldMeta.numberFormat) || has(self.fieldMeta.minValue) || has(self.fieldMeta.maxValue))",message="DROPDOWN fieldMeta does not support textAlign, verticalAlign, fontFamily, characterLimit, letterSpacing, lineHeight, text, value, direction, validationLength, validationRule, numberFormat, minValue, maxValue"
type EnvelopeFieldParameters struct {
	// EnvelopeID is the id of the template envelope the field belongs to. It cannot be changed once set.
	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1.Envelope
	// +optional
	EnvelopeID string `json:"envelopeId,omitempty"`

	// +optional
	EnvelopeIDRef *xpv2.NamespacedReference `json:"envelopeIdRef,omitempty"`

	// +optional
	EnvelopeIDSelector *xpv2.NamespacedSelector `json:"envelopeIdSelector,omitempty"`

	// RecipientID is the numeric id of the recipient who fills the field. It cannot be changed once set.
	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-documenso/apis/enveloperecipient/v1alpha1.EnvelopeRecipient
	// +optional
	RecipientID string `json:"recipientId,omitempty"`

	// +optional
	RecipientIDRef *xpv2.NamespacedReference `json:"recipientIdRef,omitempty"`

	// +optional
	RecipientIDSelector *xpv2.NamespacedSelector `json:"recipientIdSelector,omitempty"`

	// EnvelopeItemID is the id of the item (PDF) the field is placed on. It is late-initialized from the remote field when omitted.
	// +crossplane:generate:reference:type=github.com/Cliftonz/provider-documenso/apis/envelopeitem/v1alpha1.EnvelopeItem
	// +optional
	EnvelopeItemID string `json:"envelopeItemId,omitempty"`

	// +optional
	EnvelopeItemIDRef *xpv2.NamespacedReference `json:"envelopeItemIdRef,omitempty"`

	// +optional
	EnvelopeItemIDSelector *xpv2.NamespacedSelector `json:"envelopeItemIdSelector,omitempty"`

	// Type cannot be changed once set.
	// +kubebuilder:validation:Enum=SIGNATURE;FREE_SIGNATURE;INITIALS;NAME;EMAIL;DATE;TEXT;NUMBER;RADIO;CHECKBOX;DROPDOWN
	Type string `json:"type"`

	// +kubebuilder:validation:Minimum=1
	Page int `json:"page"`

	// PositionX is a percentage of the page width.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	PositionX float64 `json:"positionX"`

	// PositionY is a percentage of the page height.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	PositionY float64 `json:"positionY"`

	// Width is a percentage of the page width.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	Width float64 `json:"width"`

	// Height is a percentage of the page height.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	Height float64 `json:"height"`

	// FieldMeta holds the type specific settings. Each property is late-initialized from the remote field when omitted.
	// A FREE_SIGNATURE field has none.
	// +optional
	FieldMeta *FieldMeta `json:"fieldMeta,omitempty"`
}

type FieldMeta struct {
	// +optional
	Label *string `json:"label,omitempty"`

	// +optional
	Placeholder *string `json:"placeholder,omitempty"`

	// +optional
	Required *bool `json:"required,omitempty"`

	// +optional
	ReadOnly *bool `json:"readOnly,omitempty"`

	// +kubebuilder:validation:Minimum=8
	// +kubebuilder:validation:Maximum=96
	// +optional
	FontSize *float64 `json:"fontSize,omitempty"`

	// +kubebuilder:validation:Enum=auto;horizontal;vertical;crop
	// +optional
	Overflow *string `json:"overflow,omitempty"`

	// +kubebuilder:validation:Enum=left;center;right
	// +optional
	TextAlign *string `json:"textAlign,omitempty"`

	// +kubebuilder:validation:Enum=top;middle;bottom
	// +optional
	VerticalAlign *string `json:"verticalAlign,omitempty"`

	// +kubebuilder:validation:Enum=sans-serif;handwriting
	// +optional
	FontFamily *string `json:"fontFamily,omitempty"`

	// +kubebuilder:validation:Minimum=0
	// +optional
	CharacterLimit *float64 `json:"characterLimit,omitempty"`

	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	// +optional
	LetterSpacing *float64 `json:"letterSpacing,omitempty"`

	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	// +optional
	LineHeight *float64 `json:"lineHeight,omitempty"`

	// +optional
	Text *string `json:"text,omitempty"`

	// +optional
	Value *string `json:"value,omitempty"`

	// +optional
	DefaultValue *string `json:"defaultValue,omitempty"`

	// +kubebuilder:validation:Enum=vertical;horizontal
	// +optional
	Direction *string `json:"direction,omitempty"`

	// +optional
	ValidationLength *float64 `json:"validationLength,omitempty"`

	// +optional
	ValidationRule *string `json:"validationRule,omitempty"`

	// +optional
	NumberFormat *string `json:"numberFormat,omitempty"`

	// +optional
	MinValue *float64 `json:"minValue,omitempty"`

	// +optional
	MaxValue *float64 `json:"maxValue,omitempty"`

	// Values are the options of a RADIO, CHECKBOX or DROPDOWN field; DROPDOWN options carry only a value.
	// +optional
	Values []FieldMetaValue `json:"values,omitempty"`
}

type FieldMetaValue struct {
	// +optional
	ID *int `json:"id,omitempty"`

	// +optional
	Checked *bool `json:"checked,omitempty"`

	Value string `json:"value"`
}

type EnvelopeFieldObservation struct {
	ID             int        `json:"id"`
	EnvelopeID     string     `json:"envelopeId,omitempty"`
	EnvelopeItemID string     `json:"envelopeItemId,omitempty"`
	RecipientID    int        `json:"recipientId"`
	Type           string     `json:"type,omitempty"`
	SecondaryID    string     `json:"secondaryId,omitempty"`
	Page           int        `json:"page"`
	PositionX      float64    `json:"positionX"`
	PositionY      float64    `json:"positionY"`
	Width          float64    `json:"width"`
	Height         float64    `json:"height"`
	FieldMeta      *FieldMeta `json:"fieldMeta,omitempty"`
}

type EnvelopeFieldSpec struct {
	xpv2.ManagedResourceSpec `json:",inline"`
	ForProvider              EnvelopeFieldParameters `json:"forProvider"`
}

type EnvelopeFieldStatus struct {
	xpv2.ManagedResourceStatus `json:",inline"`
	AtProvider                 EnvelopeFieldObservation `json:"atProvider,omitempty"`
}

// +kubebuilder:object:root=true

// An EnvelopeField is a field placed on a Documenso template envelope for a recipient to fill.
// +kubebuilder:printcolumn:name="READY",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="SYNCED",type="string",JSONPath=".status.conditions[?(@.type=='Synced')].status"
// +kubebuilder:printcolumn:name="EXTERNAL-NAME",type="string",JSONPath=".metadata.annotations.crossplane\\.io/external-name"
// +kubebuilder:printcolumn:name="AGE",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,categories={crossplane,managed,documenso}
type EnvelopeField struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EnvelopeFieldSpec   `json:"spec"`
	Status EnvelopeFieldStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type EnvelopeFieldList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EnvelopeField `json:"items"`
}
