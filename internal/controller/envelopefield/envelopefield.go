// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopefield

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/envelopefield/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/controller/kit"
)

type external struct {
	client *documenso.ClientWithResponses
}

type wireField struct {
	v1alpha1.EnvelopeFieldObservation
	PositionX float64 `json:"positionX,string"`
	PositionY float64 `json:"positionY,string"`
	Width     float64 `json:"width,string"`
	Height    float64 `json:"height,string"`
}

func (f wireField) observation() v1alpha1.EnvelopeFieldObservation {
	o := f.EnvelopeFieldObservation
	o.PositionX, o.PositionY, o.Width, o.Height = f.PositionX, f.PositionY, f.Width, f.Height
	return o
}

type placement struct {
	EnvelopeItemID string              `json:"envelopeItemId,omitempty"`
	Page           int                 `json:"page"`
	PositionX      float64             `json:"positionX"`
	PositionY      float64             `json:"positionY"`
	Width          float64             `json:"width"`
	Height         float64             `json:"height"`
	FieldMeta      *v1alpha1.FieldMeta `json:"fieldMeta,omitempty"`
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.EnvelopeField) (managed.ExternalObservation, error) {
	id := meta.GetExternalName(cr)
	if id == "" {
		return managed.ExternalObservation{}, nil
	}
	numericID, err := strconv.Atoi(id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if meta.WasDeleted(cr) {
		frozen, err := kit.EnvelopeFrozen(ctx, e.client, cr.Spec.ForProvider.EnvelopeID)
		if err != nil || frozen {
			return managed.ExternalObservation{}, err
		}
	}
	resp, err := e.client.EnvelopeFieldGetWithResponse(ctx, 0, kit.ExactIDPath(numericID))
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get envelope field %s", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	return observeField(cr, resp.Body)
}

func observeField(cr *v1alpha1.EnvelopeField, raw []byte) (managed.ExternalObservation, error) {
	var f wireField
	if err := json.Unmarshal(raw, &f); err != nil {
		return managed.ExternalObservation{}, err
	}
	o := f.observation()
	remote := kit.MustConvert[placement](o)
	fp := &cr.Spec.ForProvider
	allowedRemote := remote
	allowedRemote.FieldMeta = onlyAllowedProps(fp.Type, remote.FieldMeta)
	lateInitialized := kit.LateInitialize(fp, kit.MustConvert[v1alpha1.EnvelopeFieldParameters](allowedRemote))
	desired := kit.MustConvert[placement](*fp)
	if cr.Status.AppliedGeneration == cr.GetGeneration() {
		desiredProps := kit.MustConvert[map[string]any](desired.FieldMeta)
		serverKeptProps := kit.MustConvert[map[string]any](allowedRemote.FieldMeta)
		for name := range serverKeptProps {
			serverKeptProps[name] = desiredProps[name]
		}
		desired.FieldMeta = kit.MustConvert[*v1alpha1.FieldMeta](serverKeptProps)
	}
	cr.Status.AtProvider = o
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        kit.SameJSON(desired, allowedRemote),
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func onlyAllowedProps(fieldType string, m *v1alpha1.FieldMeta) *v1alpha1.FieldMeta {
	props := kit.MustConvert[map[string]any](m)
	keepOnly(props, v1alpha1.AllowedFieldMetaProps[fieldType])
	values, _ := props["values"].([]any)
	for _, value := range values {
		keepOnly(value.(map[string]any), v1alpha1.AllowedFieldMetaValueProps[fieldType])
	}
	return kit.MustConvert[*v1alpha1.FieldMeta](props)
}

func keepOnly(props map[string]any, allowed []string) {
	for name := range props {
		if !slices.Contains(allowed, name) {
			delete(props, name)
		}
	}
}

type apiFieldMeta struct {
	Type string `json:"type"`
	*v1alpha1.FieldMeta
}

func metaType(fieldType string) string {
	return strings.ToLower(fieldType)
}

type fieldPayload struct {
	ID             int           `json:"id,omitempty"`
	Type           string        `json:"type"`
	FieldMeta      *apiFieldMeta `json:"fieldMeta,omitempty"`
	RecipientID    int           `json:"recipientId,omitempty"`
	EnvelopeItemID string        `json:"envelopeItemId,omitempty"`
	Page           int           `json:"page"`
	PositionX      float64       `json:"positionX"`
	PositionY      float64       `json:"positionY"`
	Width          float64       `json:"width"`
	Height         float64       `json:"height"`
}

func payloadOf(p v1alpha1.EnvelopeFieldParameters) fieldPayload {
	payload := fieldPayload{
		Type:           p.Type,
		EnvelopeItemID: p.EnvelopeItemID,
		Page:           p.Page,
		PositionX:      p.PositionX,
		PositionY:      p.PositionY,
		Width:          p.Width,
		Height:         p.Height,
	}
	if p.FieldMeta != nil {
		payload.FieldMeta = &apiFieldMeta{Type: metaType(p.Type), FieldMeta: p.FieldMeta}
	}
	return payload
}

func body(envelopeID string, payload fieldPayload) *bytes.Reader {
	return bytes.NewReader(kit.MustJSON(struct {
		EnvelopeID string         `json:"envelopeId"`
		Data       []fieldPayload `json:"data"`
	}{envelopeID, []fieldPayload{payload}}))
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.EnvelopeField) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	recipientID, err := strconv.Atoi(fp.RecipientID)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	payload := payloadOf(fp)
	payload.RecipientID = recipientID
	resp, err := e.client.EnvelopeFieldCreateManyWithBodyWithResponse(ctx, "application/json", body(fp.EnvelopeID, payload))
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create %s field in envelope %q", fp.Type, fp.EnvelopeID), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	var created struct {
		Data []struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body, &created); err != nil {
		return managed.ExternalCreation{}, err
	}
	meta.SetExternalName(cr, strconv.Itoa(created.Data[0].ID))
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.EnvelopeField) (managed.ExternalUpdate, error) {
	id := cr.Status.AtProvider.ID
	payload := payloadOf(cr.Spec.ForProvider)
	payload.ID = id
	resp, err := e.client.EnvelopeFieldUpdateManyWithBodyWithResponse(ctx, "application/json", body(cr.Spec.ForProvider.EnvelopeID, payload))
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update envelope field %d", id), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	var updated struct {
		Data []wireField `json:"data"`
	}
	if err := json.Unmarshal(resp.Body, &updated); err != nil {
		return managed.ExternalUpdate{}, err
	}
	cr.Status.AtProvider = updated.Data[0].observation()
	cr.Status.AppliedGeneration = cr.GetGeneration()
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.EnvelopeField) (managed.ExternalDelete, error) {
	id := cr.Status.AtProvider.ID
	resp, err := e.client.EnvelopeFieldDeleteWithBodyWithResponse(ctx, "application/json", bytes.NewReader(kit.MustJSON(map[string]int{"fieldId": id})))
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete envelope field %d", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
