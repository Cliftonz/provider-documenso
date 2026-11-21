// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopefield

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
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

type field struct {
	v1alpha1.EnvelopeFieldObservation
	PositionX float64 `json:"positionX,string"`
	PositionY float64 `json:"positionY,string"`
	Width     float64 `json:"width,string"`
	Height    float64 `json:"height,string"`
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
	resp, err := e.client.EnvelopeFieldGetWithResponse(ctx, 0, withExactFieldIDPath(numericID))
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get envelope field %s", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	var f field
	if err := json.Unmarshal(resp.Body, &f); err != nil {
		return managed.ExternalObservation{}, err
	}
	o := f.EnvelopeFieldObservation
	o.PositionX, o.PositionY, o.Width, o.Height = f.PositionX, f.PositionY, f.Width, f.Height
	remote := v1alpha1.EnvelopeFieldParameters{
		EnvelopeItemID: o.EnvelopeItemID,
		Page:           o.Page,
		PositionX:      o.PositionX,
		PositionY:      o.PositionY,
		Width:          o.Width,
		Height:         o.Height,
		FieldMeta:      o.FieldMeta,
	}
	fp := &cr.Spec.ForProvider
	lateInitialized := kit.LateInitialize(fp, remote)
	cr.Status.AtProvider = o
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        kit.SameJSON(placement(*fp), remote),
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func withExactFieldIDPath(id int) documenso.RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		req.URL.Path = path.Join(path.Dir(req.URL.Path), strconv.Itoa(id))
		return nil
	}
}

func placement(p v1alpha1.EnvelopeFieldParameters) v1alpha1.EnvelopeFieldParameters {
	return v1alpha1.EnvelopeFieldParameters{
		EnvelopeItemID: p.EnvelopeItemID,
		Page:           p.Page,
		PositionX:      p.PositionX,
		PositionY:      p.PositionY,
		Width:          p.Width,
		Height:         p.Height,
		FieldMeta:      p.FieldMeta,
	}
}

type typedMeta struct {
	Type string `json:"type"`
	*v1alpha1.FieldMeta
}

type fieldItem struct {
	ID             int        `json:"id,omitempty"`
	Type           string     `json:"type"`
	FieldMeta      *typedMeta `json:"fieldMeta,omitempty"`
	RecipientID    int        `json:"recipientId,omitempty"`
	EnvelopeItemID string     `json:"envelopeItemId,omitempty"`
	Page           int        `json:"page"`
	PositionX      float64    `json:"positionX"`
	PositionY      float64    `json:"positionY"`
	Width          float64    `json:"width"`
	Height         float64    `json:"height"`
}

func itemOf(p v1alpha1.EnvelopeFieldParameters) fieldItem {
	item := fieldItem{
		Type:           p.Type,
		EnvelopeItemID: p.EnvelopeItemID,
		Page:           p.Page,
		PositionX:      p.PositionX,
		PositionY:      p.PositionY,
		Width:          p.Width,
		Height:         p.Height,
	}
	if p.FieldMeta != nil && p.Type != "FREE_SIGNATURE" {
		item.FieldMeta = &typedMeta{Type: strings.ToLower(p.Type), FieldMeta: p.FieldMeta}
	}
	return item
}

func body(envelopeID string, item fieldItem) *bytes.Reader {
	return bytes.NewReader(kit.MustJSON(struct {
		EnvelopeID string      `json:"envelopeId"`
		Data       []fieldItem `json:"data"`
	}{envelopeID, []fieldItem{item}}))
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.EnvelopeField) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	recipientID, err := strconv.Atoi(fp.RecipientID)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	item := itemOf(fp)
	item.RecipientID = recipientID
	resp, err := e.client.EnvelopeFieldCreateManyWithBodyWithResponse(ctx, "application/json", body(fp.EnvelopeID, item))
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
	item := itemOf(cr.Spec.ForProvider)
	item.ID = id
	resp, err := e.client.EnvelopeFieldUpdateManyWithBodyWithResponse(ctx, "application/json", body(cr.Spec.ForProvider.EnvelopeID, item))
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus(fmt.Sprintf("update envelope field %d", id), resp)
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
