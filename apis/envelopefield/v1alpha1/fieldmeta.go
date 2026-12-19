// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package v1alpha1

import "slices"

const textAlignProp = "textAlign"

var universalFieldMetaProps = []string{"label", "placeholder", "required", "readOnly", "fontSize", "overflow"}

var AllowedFieldMetaProps = map[string][]string{
	"SIGNATURE": universalFieldMetaProps,
	"INITIALS":  slices.Concat(universalFieldMetaProps, []string{textAlignProp, "fontFamily"}),
	"NAME":      slices.Concat(universalFieldMetaProps, []string{textAlignProp}),
	"EMAIL":     slices.Concat(universalFieldMetaProps, []string{textAlignProp}),
	"DATE":      slices.Concat(universalFieldMetaProps, []string{textAlignProp}),
	"TEXT":      slices.Concat(universalFieldMetaProps, []string{textAlignProp, "verticalAlign", "characterLimit", "letterSpacing", "lineHeight", "text"}),
	"NUMBER":    slices.Concat(universalFieldMetaProps, []string{textAlignProp, "verticalAlign", "letterSpacing", "lineHeight", "value", "numberFormat", "minValue", "maxValue"}),
	"RADIO":     slices.Concat(universalFieldMetaProps, []string{"direction", "values"}),
	"CHECKBOX":  slices.Concat(universalFieldMetaProps, []string{"direction", "validationLength", "validationRule", "values"}),
	"DROPDOWN":  slices.Concat(universalFieldMetaProps, []string{"defaultValue", "values"}),
}

var AllowedFieldMetaValueProps = map[string][]string{
	"RADIO":    {"id", "checked", "value"},
	"CHECKBOX": {"id", "checked", "value"},
	"DROPDOWN": {"value"},
}
