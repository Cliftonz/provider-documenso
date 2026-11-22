// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

//go:build envtest

package v1alpha1_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/Cliftonz/provider-documenso/apis/envelopefield/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/testkit"
)

func apiServer(t *testing.T) client.Client {
	t.Helper()
	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "package", "crds", "envelopefield.documenso.m.clifton.quest_envelopefields.yaml")},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := env.Stop(); err != nil {
			t.Error(err)
		}
	})

	s := runtime.NewScheme()
	if err := v1alpha1.SchemeBuilder.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	kube, err := client.New(cfg, client.Options{Scheme: s})
	if err != nil {
		t.Fatal(err)
	}
	return kube
}

func field(name string, p v1alpha1.EnvelopeFieldParameters) *v1alpha1.EnvelopeField {
	return &v1alpha1.EnvelopeField{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
		Spec:       v1alpha1.EnvelopeFieldSpec{ForProvider: p},
	}
}

func text() v1alpha1.EnvelopeFieldParameters {
	return v1alpha1.EnvelopeFieldParameters{
		EnvelopeID:  ndaEnvelopeID,
		RecipientID: signerID,
		Type:        "TEXT",
		Page:        1,
		PositionX:   10,
		PositionY:   20,
		Width:       30,
		Height:      5,
	}
}

func with(edit func(*v1alpha1.EnvelopeFieldParameters)) v1alpha1.EnvelopeFieldParameters {
	p := text()
	edit(&p)
	return p
}

func withMeta(m v1alpha1.FieldMeta) v1alpha1.EnvelopeFieldParameters {
	return with(func(p *v1alpha1.EnvelopeFieldParameters) { p.FieldMeta = &m })
}

func withTypeAndMeta(typ string, m v1alpha1.FieldMeta) v1alpha1.EnvelopeFieldParameters {
	return with(func(p *v1alpha1.EnvelopeFieldParameters) { p.Type, p.FieldMeta = typ, &m })
}

func TestEnvelopeFieldValidation(t *testing.T) {
	kube := apiServer(t)

	rejected := map[string]struct {
		params v1alpha1.EnvelopeFieldParameters
		want   string
	}{
		"no-envelope": {
			params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.EnvelopeID = "" }),
			want:   "at least one of envelopeId, envelopeIdRef, envelopeIdSelector",
		},
		"no-recipient": {
			params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.RecipientID = "" }),
			want:   "at least one of recipientId, recipientIdRef, recipientIdSelector",
		},
		"bad-type":            {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.Type = "STAMP" }), want: `Unsupported value: "STAMP"`},
		"page-zero":           {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.Page = 0 }), want: "spec.forProvider.page: Invalid value"},
		"negative-position-x": {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.PositionX = -0.5 }), want: "spec.forProvider.positionX: Invalid value"},
		"large-position-x":    {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.PositionX = 100.5 }), want: "spec.forProvider.positionX: Invalid value"},
		"negative-position-y": {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.PositionY = -0.5 }), want: "spec.forProvider.positionY: Invalid value"},
		"large-position-y":    {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.PositionY = 100.5 }), want: "spec.forProvider.positionY: Invalid value"},
		"negative-width":      {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.Width = -0.5 }), want: "spec.forProvider.width: Invalid value"},
		"large-width":         {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.Width = 100.5 }), want: "spec.forProvider.width: Invalid value"},
		"negative-height":     {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.Height = -0.5 }), want: "spec.forProvider.height: Invalid value"},
		"large-height":        {params: with(func(p *v1alpha1.EnvelopeFieldParameters) { p.Height = 100.5 }), want: "spec.forProvider.height: Invalid value"},
		"small-font-size":     {params: withMeta(v1alpha1.FieldMeta{FontSize: testkit.Ptr(7.5)}), want: "spec.forProvider.fieldMeta.fontSize: Invalid value"},
		"large-font-size":     {params: withMeta(v1alpha1.FieldMeta{FontSize: testkit.Ptr(96.5)}), want: "spec.forProvider.fieldMeta.fontSize: Invalid value"},
		"bad-overflow":        {params: withMeta(v1alpha1.FieldMeta{Overflow: testkit.Ptr("wrap")}), want: `Unsupported value: "wrap"`},
		"bad-text-align":      {params: withMeta(v1alpha1.FieldMeta{TextAlign: testkit.Ptr("justify")}), want: `Unsupported value: "justify"`},
		"bad-vertical-align":  {params: withMeta(v1alpha1.FieldMeta{VerticalAlign: testkit.Ptr("center")}), want: `Unsupported value: "center"`},
		"bad-font-family":     {params: withMeta(v1alpha1.FieldMeta{FontFamily: testkit.Ptr("serif")}), want: `Unsupported value: "serif"`},
		"bad-direction":       {params: withMeta(v1alpha1.FieldMeta{Direction: testkit.Ptr("diagonal")}), want: `Unsupported value: "diagonal"`},
		"negative-char-limit": {params: withMeta(v1alpha1.FieldMeta{CharacterLimit: testkit.Ptr(-1.0)}), want: "spec.forProvider.fieldMeta.characterLimit: Invalid value"},
		"negative-spacing":    {params: withMeta(v1alpha1.FieldMeta{LetterSpacing: testkit.Ptr(-0.5)}), want: "spec.forProvider.fieldMeta.letterSpacing: Invalid value"},
		"large-spacing":       {params: withMeta(v1alpha1.FieldMeta{LetterSpacing: testkit.Ptr(100.5)}), want: "spec.forProvider.fieldMeta.letterSpacing: Invalid value"},
		"small-line-height":   {params: withMeta(v1alpha1.FieldMeta{LineHeight: testkit.Ptr(0.5)}), want: "spec.forProvider.fieldMeta.lineHeight: Invalid value"},
		"large-line-height":   {params: withMeta(v1alpha1.FieldMeta{LineHeight: testkit.Ptr(10.5)}), want: "spec.forProvider.fieldMeta.lineHeight: Invalid value"},
		"checkbox-value-without-id": {
			params: with(func(p *v1alpha1.EnvelopeFieldParameters) {
				p.Type = "CHECKBOX"
				p.FieldMeta = &v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{Checked: testkit.Ptr(true), Value: "Yes"}}}
			}),
			want: "RADIO and CHECKBOX values require id and checked",
		},
		"radio-value-without-checked": {
			params: with(func(p *v1alpha1.EnvelopeFieldParameters) {
				p.Type = "RADIO"
				p.FieldMeta = &v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{ID: testkit.Ptr(1), Value: "A"}}}
			}),
			want: "RADIO and CHECKBOX values require id and checked",
		},
		"meta-on-free-signature": {
			params: with(func(p *v1alpha1.EnvelopeFieldParameters) {
				p.Type = "FREE_SIGNATURE"
				p.FieldMeta = &v1alpha1.FieldMeta{Label: testkit.Ptr("Sign here")}
			}),
			want: "fieldMeta is not allowed for FREE_SIGNATURE",
		},
		"dropdown-value-with-id": {
			params: withTypeAndMeta("DROPDOWN", v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{ID: testkit.Ptr(1), Value: "Option 1"}}}),
			want:   "DROPDOWN values carry only value",
		},
		"dropdown-value-with-checked": {
			params: withTypeAndMeta("DROPDOWN", v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{Checked: testkit.Ptr(false), Value: "Option 1"}}}),
			want:   "DROPDOWN values carry only value",
		},
	}
	for name, tc := range rejected {
		t.Run(name, func(t *testing.T) {
			err := kube.Create(t.Context(), field(name, tc.params))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("create error = %v, want it to contain %q", err, tc.want)
			}
		})
	}

	typeSpecificProps := []struct {
		name string
		meta v1alpha1.FieldMeta
	}{
		{"textAlign", v1alpha1.FieldMeta{TextAlign: testkit.Ptr("left")}},
		{"verticalAlign", v1alpha1.FieldMeta{VerticalAlign: testkit.Ptr("top")}},
		{"fontFamily", v1alpha1.FieldMeta{FontFamily: testkit.Ptr("handwriting")}},
		{"characterLimit", v1alpha1.FieldMeta{CharacterLimit: testkit.Ptr(4.0)}},
		{"letterSpacing", v1alpha1.FieldMeta{LetterSpacing: testkit.Ptr(1.0)}},
		{"lineHeight", v1alpha1.FieldMeta{LineHeight: testkit.Ptr(1.0)}},
		{"text", v1alpha1.FieldMeta{Text: testkit.Ptr("prefilled")}},
		{"value", v1alpha1.FieldMeta{Value: testkit.Ptr("3")}},
		{"defaultValue", v1alpha1.FieldMeta{DefaultValue: testkit.Ptr("Option 1")}},
		{"direction", v1alpha1.FieldMeta{Direction: testkit.Ptr("vertical")}},
		{"validationLength", v1alpha1.FieldMeta{ValidationLength: testkit.Ptr(1.0)}},
		{"validationRule", v1alpha1.FieldMeta{ValidationRule: testkit.Ptr("Select at least")}},
		{"numberFormat", v1alpha1.FieldMeta{NumberFormat: testkit.Ptr("123,456,789.00")}},
		{"minValue", v1alpha1.FieldMeta{MinValue: testkit.Ptr(0.0)}},
		{"maxValue", v1alpha1.FieldMeta{MaxValue: testkit.Ptr(5.0)}},
		{"values", v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{ID: testkit.Ptr(1), Checked: testkit.Ptr(true), Value: "A"}}}},
	}
	for typ, allowed := range v1alpha1.AllowedFieldMetaProps {
		var unsupported []string
		for _, p := range typeSpecificProps {
			if !slices.Contains(allowed, p.name) {
				unsupported = append(unsupported, p.name)
			}
		}
		subject := typ + " fieldMeta does not"
		if slices.Contains([]string{"NAME", "EMAIL", "DATE"}, typ) {
			subject = "NAME, EMAIL and DATE fieldMeta do not"
		}
		want := subject + " support " + strings.Join(unsupported, ", ")
		for _, p := range typeSpecificProps {
			if slices.Contains(allowed, p.name) {
				continue
			}
			t.Run(typ+" rejects "+p.name, func(t *testing.T) {
				err := kube.Create(t.Context(), field(strings.ToLower(typ+"-"+p.name), withTypeAndMeta(typ, p.meta)))
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("create error = %v, want it to contain %q", err, want)
				}
			})
		}
	}

	accepted := map[string]v1alpha1.EnvelopeFieldParameters{
		"lower-limits": with(func(p *v1alpha1.EnvelopeFieldParameters) {
			p.PositionX, p.PositionY, p.Width, p.Height = 0, 0, 0, 0
			p.FieldMeta = &v1alpha1.FieldMeta{FontSize: testkit.Ptr(8.0), CharacterLimit: testkit.Ptr(0.0), LetterSpacing: testkit.Ptr(0.0), LineHeight: testkit.Ptr(1.0)}
		}),
		"upper-limits": with(func(p *v1alpha1.EnvelopeFieldParameters) {
			p.PositionX, p.PositionY, p.Width, p.Height = 100, 100, 100, 100
			p.FieldMeta = &v1alpha1.FieldMeta{FontSize: testkit.Ptr(96.0), LetterSpacing: testkit.Ptr(100.0), LineHeight: testkit.Ptr(10.0)}
		}),
		"fractional-positions": with(func(p *v1alpha1.EnvelopeFieldParameters) {
			p.PositionX, p.PositionY, p.Width, p.Height = 12.345, 31.5, 25.25, 4.75
		}),
		"refs": with(func(p *v1alpha1.EnvelopeFieldParameters) {
			p.EnvelopeID, p.RecipientID = "", ""
			p.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
			p.RecipientIDRef = &xpv2.NamespacedReference{Name: "signer"}
			p.EnvelopeItemIDRef = &xpv2.NamespacedReference{Name: "nda"}
		}),
		"selectors": with(func(p *v1alpha1.EnvelopeFieldParameters) {
			p.EnvelopeID, p.RecipientID = "", ""
			p.EnvelopeIDSelector = &xpv2.NamespacedSelector{MatchLabels: map[string]string{"app": "nda"}}
			p.RecipientIDSelector = &xpv2.NamespacedSelector{MatchLabels: map[string]string{"app": "nda"}}
			p.EnvelopeItemIDSelector = &xpv2.NamespacedSelector{MatchLabels: map[string]string{"app": "nda"}}
		}),
		"signature-label": withTypeAndMeta("SIGNATURE", v1alpha1.FieldMeta{Label: testkit.Ptr("Sign here")}),
		"initials-supported-props": withTypeAndMeta("INITIALS", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Initials"), Placeholder: testkit.Ptr("AB"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"),
			TextAlign: testkit.Ptr("right"), FontFamily: testkit.Ptr("handwriting"),
		}),
		"initials-sans-serif": withTypeAndMeta("INITIALS", v1alpha1.FieldMeta{FontFamily: testkit.Ptr("sans-serif")}),
		"name-supported-props": withTypeAndMeta("NAME", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Name"), Placeholder: testkit.Ptr("Jane"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"), TextAlign: testkit.Ptr("right"),
		}),
		"email-supported-props": withTypeAndMeta("EMAIL", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Email"), Placeholder: testkit.Ptr("a@b.c"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"), TextAlign: testkit.Ptr("right"),
		}),
		"date-supported-props": withTypeAndMeta("DATE", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Date"), Placeholder: testkit.Ptr("today"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"), TextAlign: testkit.Ptr("right"),
		}),
		"text-supported-props": withTypeAndMeta("TEXT", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Company"), Placeholder: testkit.Ptr("Acme"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"),
			TextAlign: testkit.Ptr("right"), VerticalAlign: testkit.Ptr("bottom"), Text: testkit.Ptr("prefilled"), CharacterLimit: testkit.Ptr(40.0), LetterSpacing: testkit.Ptr(1.5), LineHeight: testkit.Ptr(1.2),
		}),
		"number-supported-props": withTypeAndMeta("NUMBER", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Count"), Placeholder: testkit.Ptr("0"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"),
			TextAlign: testkit.Ptr("right"), VerticalAlign: testkit.Ptr("bottom"), Value: testkit.Ptr("3"), MinValue: testkit.Ptr(-5.0), MaxValue: testkit.Ptr(5.0), NumberFormat: testkit.Ptr("123,456,789.00"),
			LetterSpacing: testkit.Ptr(1.5), LineHeight: testkit.Ptr(1.2),
		}),
		"radio-supported-props": withTypeAndMeta("RADIO", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Pick"), Placeholder: testkit.Ptr("one"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"),
			Direction: testkit.Ptr("horizontal"), Values: []v1alpha1.FieldMetaValue{{ID: testkit.Ptr(1), Checked: testkit.Ptr(true), Value: "A"}},
		}),
		"checkbox-supported-props": withTypeAndMeta("CHECKBOX", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Agree"), Placeholder: testkit.Ptr("tick"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"),
			Direction: testkit.Ptr("vertical"), Values: []v1alpha1.FieldMetaValue{{ID: testkit.Ptr(1), Checked: testkit.Ptr(true), Value: "Yes"}},
			ValidationRule: testkit.Ptr("Select at least"), ValidationLength: testkit.Ptr(1.0),
		}),
		"dropdown-supported-props": withTypeAndMeta("DROPDOWN", v1alpha1.FieldMeta{
			Label: testkit.Ptr("Choose"), Placeholder: testkit.Ptr("pick"), Required: testkit.Ptr(true), ReadOnly: testkit.Ptr(false), FontSize: testkit.Ptr(12.0), Overflow: testkit.Ptr("crop"),
			DefaultValue: testkit.Ptr("Option 1"), Values: []v1alpha1.FieldMetaValue{{Value: "Option 1"}},
		}),
		"enums-auto-left-top":            withMeta(v1alpha1.FieldMeta{Overflow: testkit.Ptr("auto"), TextAlign: testkit.Ptr("left"), VerticalAlign: testkit.Ptr("top")}),
		"enums-horizontal-center-middle": withMeta(v1alpha1.FieldMeta{Overflow: testkit.Ptr("horizontal"), TextAlign: testkit.Ptr("center"), VerticalAlign: testkit.Ptr("middle")}),
		"enums-vertical":                 withMeta(v1alpha1.FieldMeta{Overflow: testkit.Ptr("vertical")}),
		"dropdown-value-only": with(func(p *v1alpha1.EnvelopeFieldParameters) {
			p.Type = "DROPDOWN"
			p.FieldMeta = &v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{Value: "Option 1"}}}
		}),
		"checkbox-with-id-and-checked": with(func(p *v1alpha1.EnvelopeFieldParameters) {
			p.Type = "CHECKBOX"
			p.FieldMeta = &v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{ID: testkit.Ptr(1), Checked: testkit.Ptr(false), Value: "Yes"}}}
		}),
	}
	for name, p := range accepted {
		t.Run(name, func(t *testing.T) {
			if err := kube.Create(t.Context(), field(name, p)); err != nil {
				t.Errorf("create error = %v, want none", err)
			}
		})
	}

	t.Run("the remaining documented types are accepted", func(t *testing.T) {
		for _, typ := range []string{"SIGNATURE", "FREE_SIGNATURE", "INITIALS", "NAME", "EMAIL", "DATE", "NUMBER", "RADIO", "CHECKBOX", "DROPDOWN"} {
			f := field("type-"+strings.ToLower(strings.ReplaceAll(typ, "_", "-")), with(func(p *v1alpha1.EnvelopeFieldParameters) { p.Type = typ }))
			if err := kube.Create(t.Context(), f); err != nil {
				t.Errorf("type %q: create error = %v, want none", typ, err)
			}
		}
	})

	immutable := map[string]struct {
		edit func(*v1alpha1.EnvelopeFieldParameters)
		want string
	}{
		"change-envelope": {edit: func(p *v1alpha1.EnvelopeFieldParameters) { p.EnvelopeID = "envelope_other" }, want: "envelopeId is immutable"},
		"remove-envelope": {edit: func(p *v1alpha1.EnvelopeFieldParameters) {
			p.EnvelopeID = ""
			p.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
		}, want: "envelopeId is immutable"},
		"change-recipient": {edit: func(p *v1alpha1.EnvelopeFieldParameters) { p.RecipientID = "8" }, want: "recipientId is immutable"},
		"remove-recipient": {edit: func(p *v1alpha1.EnvelopeFieldParameters) {
			p.RecipientID = ""
			p.RecipientIDRef = &xpv2.NamespacedReference{Name: "signer"}
		}, want: "recipientId is immutable"},
		"change-type": {edit: func(p *v1alpha1.EnvelopeFieldParameters) { p.Type = "NUMBER" }, want: "type is immutable"},
	}
	for name, tc := range immutable {
		t.Run(name, func(t *testing.T) {
			f := field(name, text())
			if err := kube.Create(t.Context(), f); err != nil {
				t.Fatal(err)
			}
			tc.edit(&f.Spec.ForProvider)
			err := kube.Update(t.Context(), f)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("update error = %v, want it to contain %q", err, tc.want)
			}
		})
	}

	allowed := map[string]struct {
		created v1alpha1.EnvelopeFieldParameters
		edit    func(*v1alpha1.EnvelopeFieldParameters)
	}{
		"resolve-envelope-and-recipient": {
			created: with(func(p *v1alpha1.EnvelopeFieldParameters) {
				p.EnvelopeID, p.RecipientID = "", ""
				p.EnvelopeIDRef = &xpv2.NamespacedReference{Name: "nda"}
				p.RecipientIDRef = &xpv2.NamespacedReference{Name: "signer"}
			}),
			edit: func(p *v1alpha1.EnvelopeFieldParameters) { p.EnvelopeID, p.RecipientID = ndaEnvelopeID, signerID },
		},
		"move-and-relabel": {
			created: text(),
			edit: func(p *v1alpha1.EnvelopeFieldParameters) {
				p.EnvelopeItemID = ndaItemID
				p.Page, p.PositionX, p.PositionY, p.Width, p.Height = 2, 20, 30, 40, 6
				p.FieldMeta = &v1alpha1.FieldMeta{Label: testkit.Ptr("Renamed")}
			},
		},
	}
	for name, tc := range allowed {
		t.Run(name, func(t *testing.T) {
			f := field(name, tc.created)
			if err := kube.Create(t.Context(), f); err != nil {
				t.Fatal(err)
			}
			tc.edit(&f.Spec.ForProvider)
			if err := kube.Update(t.Context(), f); err != nil {
				t.Errorf("update error = %v, want none", err)
			}
		})
	}

	t.Run("values-entry-without-value", func(t *testing.T) {
		f := field("values-entry-without-value", with(func(p *v1alpha1.EnvelopeFieldParameters) {
			p.Type = "CHECKBOX"
			p.FieldMeta = &v1alpha1.FieldMeta{Values: []v1alpha1.FieldMetaValue{{ID: testkit.Ptr(1), Checked: testkit.Ptr(true)}}}
		}))
		u, err := runtime.DefaultUnstructuredConverter.ToUnstructured(f)
		if err != nil {
			t.Fatal(err)
		}
		values, _, err := unstructured.NestedSlice(u, "spec", "forProvider", "fieldMeta", "values")
		if err != nil {
			t.Fatal(err)
		}
		delete(values[0].(map[string]any), "value")
		if err := unstructured.SetNestedSlice(u, values, "spec", "forProvider", "fieldMeta", "values"); err != nil {
			t.Fatal(err)
		}
		obj := &unstructured.Unstructured{Object: u}
		obj.SetGroupVersionKind(v1alpha1.EnvelopeFieldGroupVersionKind)
		err = kube.Create(t.Context(), obj)
		if want := "spec.forProvider.fieldMeta.values[0].value: Required value"; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("create error = %v, want it to contain %q", err, want)
		}
	})
}
