// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package enveloperecipient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/enveloperecipient/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/controller/kit"
)

type external struct {
	client *documenso.ClientWithResponses
}

type recipient struct {
	v1alpha1.EnvelopeRecipientObservation
	AuthOptions struct {
		AccessAuth []string `json:"accessAuth"`
		ActionAuth []string `json:"actionAuth"`
	} `json:"authOptions"`
}

func (r recipient) observation() v1alpha1.EnvelopeRecipientObservation {
	o := r.EnvelopeRecipientObservation
	o.AccessAuth, o.ActionAuth = r.AuthOptions.AccessAuth, r.AuthOptions.ActionAuth
	return o
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.EnvelopeRecipient) (managed.ExternalObservation, error) {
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
	resp, err := e.client.EnvelopeRecipientGetWithResponse(ctx, 0, kit.ExactIDPath(numericID))
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get envelope recipient %s", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	var r recipient
	if err := json.Unmarshal(resp.Body, &r); err != nil {
		return managed.ExternalObservation{}, err
	}
	o := r.observation()
	remote := withoutEnvelope(kit.MustConvert[v1alpha1.EnvelopeRecipientParameters](o))
	fp := &cr.Spec.ForProvider
	lateInitialized := lateInitializeKeepingEmptyAuth(fp, remote)
	cr.Status.AtProvider = o
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        kit.SameJSON(withoutEnvelope(*fp), remote),
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func withoutEnvelope(p v1alpha1.EnvelopeRecipientParameters) v1alpha1.EnvelopeRecipientParameters {
	p.EnvelopeID, p.EnvelopeIDRef, p.EnvelopeIDSelector = "", nil, nil
	return p
}

func lateInitializeKeepingEmptyAuth(fp *v1alpha1.EnvelopeRecipientParameters, remote v1alpha1.EnvelopeRecipientParameters) bool {
	if fp.AccessAuth != nil {
		remote.AccessAuth = fp.AccessAuth
	}
	if fp.ActionAuth != nil {
		remote.ActionAuth = fp.ActionAuth
	}
	return kit.LateInitialize(fp, remote)
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.EnvelopeRecipient) (managed.ExternalCreation, error) {
	newRecipient := withoutEnvelope(cr.Spec.ForProvider)
	body := kit.MustJSON(struct {
		EnvelopeID string                                 `json:"envelopeId"`
		Data       []v1alpha1.EnvelopeRecipientParameters `json:"data"`
	}{cr.Spec.ForProvider.EnvelopeID, []v1alpha1.EnvelopeRecipientParameters{newRecipient}})
	resp, err := e.client.EnvelopeRecipientCreateManyWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create envelope recipient %q", newRecipient.Name), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	var created struct {
		Data []v1alpha1.EnvelopeRecipientObservation `json:"data"`
	}
	if err := json.Unmarshal(resp.Body, &created); err != nil {
		return managed.ExternalCreation{}, err
	}
	meta.SetExternalName(cr, strconv.Itoa(created.Data[0].ID))
	return managed.ExternalCreation{}, nil
}

type recipientUpdate struct {
	ID int `json:"id"`
	v1alpha1.EnvelopeRecipientParameters
	AccessAuth []string `json:"accessAuth"`
	ActionAuth []string `json:"actionAuth"`
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.EnvelopeRecipient) (managed.ExternalUpdate, error) {
	id := cr.Status.AtProvider.ID
	changed := withoutEnvelope(cr.Spec.ForProvider)
	body := kit.MustJSON(struct {
		EnvelopeID string            `json:"envelopeId"`
		Data       []recipientUpdate `json:"data"`
	}{cr.Spec.ForProvider.EnvelopeID, []recipientUpdate{{
		ID:                          id,
		EnvelopeRecipientParameters: changed,
		AccessAuth:                  append([]string{}, changed.AccessAuth...),
		ActionAuth:                  append([]string{}, changed.ActionAuth...),
	}}})
	resp, err := e.client.EnvelopeRecipientUpdateManyWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update envelope recipient %d", id), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	var updated struct {
		Data []recipient `json:"data"`
	}
	if err := json.Unmarshal(resp.Body, &updated); err != nil {
		return managed.ExternalUpdate{}, err
	}
	cr.Status.AtProvider = updated.Data[0].observation()
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.EnvelopeRecipient) (managed.ExternalDelete, error) {
	id := cr.Status.AtProvider.ID
	body := kit.MustJSON(map[string]int{"recipientId": id})
	resp, err := e.client.EnvelopeRecipientDeleteWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete envelope recipient %d", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
