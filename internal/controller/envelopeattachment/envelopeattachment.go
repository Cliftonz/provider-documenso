// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopeattachment

import (
	"context"
	"fmt"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/envelopeattachment/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/controller/kit"
)

type external struct {
	client *documenso.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.EnvelopeAttachment) (managed.ExternalObservation, error) {
	id := meta.GetExternalName(cr)
	if id == "" {
		return managed.ExternalObservation{}, nil
	}
	fp := cr.Spec.ForProvider
	if meta.WasDeleted(cr) {
		frozen, err := kit.EnvelopeFrozen(ctx, e.client, fp.EnvelopeID)
		if err != nil {
			return managed.ExternalObservation{}, err
		}
		if frozen {
			return managed.ExternalObservation{}, nil
		}
	}
	resp, err := e.client.EnvelopeAttachmentFindWithResponse(ctx, &documenso.EnvelopeAttachmentFindParams{EnvelopeId: fp.EnvelopeID})
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("list attachments of envelope %q", fp.EnvelopeID), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	return observeAttachment(cr, resp), nil
}

func observeAttachment(cr *v1alpha1.EnvelopeAttachment, resp *documenso.EnvelopeAttachmentFindResponse) managed.ExternalObservation {
	id := meta.GetExternalName(cr)
	fp := cr.Spec.ForProvider
	for _, a := range resp.JSON200.Data {
		if a.Id == id {
			cr.Status.AtProvider = v1alpha1.EnvelopeAttachmentObservation{
				ID:         a.Id,
				EnvelopeID: fp.EnvelopeID,
				Type:       string(a.Type),
				Label:      a.Label,
				URL:        a.Data,
			}
			cr.SetConditions(xpv2.Available())
			return managed.ExternalObservation{
				ResourceExists:   true,
				ResourceUpToDate: fp.Label == a.Label && fp.URL == a.Data,
			}
		}
	}
	return managed.ExternalObservation{}
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.EnvelopeAttachment) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	body := documenso.EnvelopeAttachmentCreateJSONRequestBody{EnvelopeId: fp.EnvelopeID}
	body.Data.Label = fp.Label
	body.Data.Data = fp.URL
	resp, err := e.client.EnvelopeAttachmentCreateWithResponse(ctx, body)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create attachment %q on envelope %q", fp.Label, fp.EnvelopeID), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	meta.SetExternalName(cr, resp.JSON200.Id)
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.EnvelopeAttachment) (managed.ExternalUpdate, error) {
	id := meta.GetExternalName(cr)
	body := documenso.EnvelopeAttachmentUpdateJSONRequestBody{Id: id}
	body.Data.Label = cr.Spec.ForProvider.Label
	body.Data.Data = cr.Spec.ForProvider.URL
	resp, err := e.client.EnvelopeAttachmentUpdateWithResponse(ctx, body)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update attachment %q", id), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	cr.Status.AtProvider.Label = body.Data.Label
	cr.Status.AtProvider.URL = body.Data.Data
	return managed.ExternalUpdate{}, nil
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.EnvelopeAttachment) (managed.ExternalDelete, error) {
	id := meta.GetExternalName(cr)
	resp, err := e.client.EnvelopeAttachmentDeleteWithResponse(ctx, documenso.EnvelopeAttachmentDeleteJSONRequestBody{Id: id})
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete attachment %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
