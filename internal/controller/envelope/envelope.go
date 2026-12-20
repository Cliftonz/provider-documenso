// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelope

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/envelope/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/controller/kit"
)

type external struct {
	client *documenso.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.Envelope) (managed.ExternalObservation, error) {
	id := meta.GetExternalName(cr)
	if id == "" {
		return managed.ExternalObservation{}, nil
	}
	resp, err := e.client.EnvelopeGetWithResponse(ctx, id)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get envelope %q", id), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	var o v1alpha1.EnvelopeObservation
	if err := json.Unmarshal(resp.Body, &o); err != nil {
		return managed.ExternalObservation{}, err
	}
	if o.DeletedAt != nil {
		return managed.ExternalObservation{}, nil
	}
	fp := &cr.Spec.ForProvider
	if o.Type != fp.Type {
		return managed.ExternalObservation{}, fmt.Errorf("envelope %s is a %s, spec says %s", id, o.Type, fp.Type)
	}
	lateInitialized := lateInitializeExceptFolderAndEmptyAuth(fp, remoteParameters(o))
	cr.Status.AtProvider = o
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        fieldsUpToDate(cr) && !actionPending(cr),
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func remoteParameters(o v1alpha1.EnvelopeObservation) v1alpha1.EnvelopeParameters {
	remote := kit.MustConvert[v1alpha1.EnvelopeParameters](map[string]any{
		"title":            o.Title,
		"externalId":       o.ExternalID,
		"visibility":       o.Visibility,
		"globalAccessAuth": o.AuthOptions.GlobalAccessAuth,
		"globalActionAuth": o.AuthOptions.GlobalActionAuth,
		"folderId":         o.FolderID,
		"templateType":     o.TemplateType,
		"meta":             o.DocumentMeta,
	})
	if o.Type == "DOCUMENT" {
		remote.TemplateType = nil
	}
	return remote
}

func fieldsUpToDate(cr *v1alpha1.Envelope) bool {
	desired := cr.Spec.ForProvider
	desired.Type, desired.FolderIDRef, desired.FolderIDSelector, desired.Distribute, desired.Template, desired.Cancel, desired.CancelReason, desired.Redistribute = "", nil, nil, nil, nil, nil, nil, nil
	return kit.SameJSON(desired, remoteParameters(cr.Status.AtProvider))
}

func actionPending(cr *v1alpha1.Envelope) bool {
	return distributePending(cr) || cancelPending(cr) || redistributePending(cr)
}

func redistributePending(cr *v1alpha1.Envelope) bool {
	token := cr.Spec.ForProvider.Redistribute
	return token != nil && *token != cr.Status.Redistributed && cr.Status.AtProvider.Status == "PENDING"
}

func distributePending(cr *v1alpha1.Envelope) bool {
	return kit.Value(cr.Spec.ForProvider.Distribute) && cr.Status.AtProvider.Status == "DRAFT"
}

func cancelPending(cr *v1alpha1.Envelope) bool {
	return kit.Value(cr.Spec.ForProvider.Cancel) && cr.Status.AtProvider.Status == "PENDING"
}

func lateInitializeExceptFolderAndEmptyAuth(fp *v1alpha1.EnvelopeParameters, remote v1alpha1.EnvelopeParameters) bool {
	remote.FolderID = fp.FolderID
	if fp.GlobalAccessAuth != nil {
		remote.GlobalAccessAuth = fp.GlobalAccessAuth
	}
	if fp.GlobalActionAuth != nil {
		remote.GlobalActionAuth = fp.GlobalActionAuth
	}
	return kit.LateInitialize(fp, remote)
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.Envelope) (managed.ExternalCreation, error) {
	if cr.Spec.ForProvider.Template != nil {
		return managed.ExternalCreation{}, e.createFromTemplate(ctx, cr)
	}
	p := cr.Spec.ForProvider
	p.FolderIDRef, p.FolderIDSelector, p.TemplateType, p.Distribute, p.Cancel, p.CancelReason, p.Redistribute = nil, nil, nil, nil, nil, nil, nil
	payload := kit.MustJSON(p)
	contentType, body := mustMultipartPayload(payload)
	resp, err := e.client.EnvelopeCreateWithBodyWithResponse(ctx, contentType, body)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create envelope %q", p.Title), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	meta.SetExternalName(cr, resp.JSON200.Id)
	return managed.ExternalCreation{}, nil
}

func (e *external) createFromTemplate(ctx context.Context, cr *v1alpha1.Envelope) error {
	fp := cr.Spec.ForProvider
	payload := kit.MustJSON(struct {
		EnvelopeID         *string                      `json:"envelopeId"`
		ExternalID         *string                      `json:"externalId,omitempty"`
		FolderID           *string                      `json:"folderId,omitempty"`
		Recipients         []v1alpha1.TemplateRecipient `json:"recipients,omitempty"`
		DistributeDocument *bool                        `json:"distributeDocument,omitempty"`
	}{
		EnvelopeID:         fp.Template.ID,
		ExternalID:         fp.ExternalID,
		FolderID:           fp.FolderID,
		Recipients:         fp.Template.Recipients,
		DistributeDocument: fp.Distribute,
	})
	contentType, body := mustMultipartPayload(payload)
	resp, err := e.client.EnvelopeUseWithBodyWithResponse(ctx, contentType, body)
	if err != nil {
		return err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create envelope %q from template", fp.Title), resp); err != nil {
		return err
	}
	meta.SetExternalName(cr, resp.JSON200.Id)
	return nil
}

func mustMultipartPayload(payload []byte) (string, *bytes.Buffer) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if err := errors.Join(w.WriteField("payload", string(payload)), w.Close()); err != nil {
		panic(err)
	}
	return w.FormDataContentType(), &body
}

type dataWithNullFolderAndEmptyAuth struct {
	v1alpha1.EnvelopeParameters
	GlobalAccessAuth []string `json:"globalAccessAuth"`
	GlobalActionAuth []string `json:"globalActionAuth"`
	FolderID         *string  `json:"folderId"`
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.Envelope) (managed.ExternalUpdate, error) {
	sendPending := distributePending(cr)
	sendCancel := cancelPending(cr)
	sendRedistribute := redistributePending(cr)
	if !fieldsUpToDate(cr) {
		if err := e.updateFields(ctx, cr); err != nil {
			return managed.ExternalUpdate{}, err
		}
	}
	if sendPending {
		return managed.ExternalUpdate{}, e.distribute(ctx, cr)
	}
	if sendCancel {
		return managed.ExternalUpdate{}, e.cancel(ctx, cr)
	}
	if sendRedistribute {
		return managed.ExternalUpdate{}, e.redistribute(ctx, cr)
	}
	return managed.ExternalUpdate{}, nil
}

func (e *external) distribute(ctx context.Context, cr *v1alpha1.Envelope) error {
	id := meta.GetExternalName(cr)
	resp, err := e.client.EnvelopeDistributeWithResponse(ctx, documenso.EnvelopeDistributeJSONRequestBody{EnvelopeId: id})
	if err != nil {
		return err
	}
	if err := kit.CheckStatus(fmt.Sprintf("distribute envelope %q", id), resp); err != nil {
		return err
	}
	cr.Status.AtProvider.Status = "PENDING"
	cr.Status.Redistributed = kit.Value(cr.Spec.ForProvider.Redistribute)
	return nil
}

func (e *external) cancel(ctx context.Context, cr *v1alpha1.Envelope) error {
	id := meta.GetExternalName(cr)
	resp, err := e.client.EnvelopeCancelWithResponse(ctx, documenso.EnvelopeCancelJSONRequestBody{EnvelopeId: id, Reason: cr.Spec.ForProvider.CancelReason})
	if err != nil {
		return err
	}
	if err := kit.CheckStatus(fmt.Sprintf("cancel envelope %q", id), resp); err != nil {
		return err
	}
	cr.Status.AtProvider.Status = "CANCELLED"
	return nil
}

func (e *external) redistribute(ctx context.Context, cr *v1alpha1.Envelope) error {
	id := meta.GetExternalName(cr)
	unsigned, err := e.notSignedRecipients(ctx, id)
	if err != nil {
		return err
	}
	if len(unsigned) > 0 {
		resp, err := e.client.EnvelopeRedistributeWithResponse(ctx, documenso.EnvelopeRedistributeJSONRequestBody{EnvelopeId: id, Recipients: unsigned})
		if err != nil {
			return err
		}
		if err := kit.CheckStatus(fmt.Sprintf("redistribute envelope %q", id), resp); err != nil {
			return err
		}
	}
	cr.Status.Redistributed = *cr.Spec.ForProvider.Redistribute
	return nil
}

type envelopeRecipients struct {
	Recipients []struct {
		ID            float32 `json:"id"`
		SigningStatus string  `json:"signingStatus"`
	} `json:"recipients"`
}

func (e *external) notSignedRecipients(ctx context.Context, id string) ([]float32, error) {
	resp, err := e.client.EnvelopeGetWithResponse(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("get envelope %q", id), resp); err != nil {
		return nil, err
	}
	var envelope envelopeRecipients
	if err := json.Unmarshal(resp.Body, &envelope); err != nil {
		return nil, err
	}
	var unsigned []float32
	for _, r := range envelope.Recipients {
		if r.SigningStatus == "NOT_SIGNED" {
			unsigned = append(unsigned, r.ID)
		}
	}
	return unsigned, nil
}

func (e *external) updateFields(ctx context.Context, cr *v1alpha1.Envelope) error {
	id := meta.GetExternalName(cr)
	data := cr.Spec.ForProvider
	data.Type, data.FolderIDRef, data.FolderIDSelector, data.Meta, data.Distribute, data.Template, data.Cancel, data.CancelReason, data.Redistribute = "", nil, nil, nil, nil, nil, nil, nil, nil
	body := kit.MustJSON(struct {
		EnvelopeID string                         `json:"envelopeId"`
		Data       dataWithNullFolderAndEmptyAuth `json:"data"`
		Meta       *v1alpha1.EnvelopeMeta         `json:"meta,omitempty"`
	}{id, dataWithNullFolderAndEmptyAuth{
		EnvelopeParameters: data,
		GlobalAccessAuth:   append([]string{}, data.GlobalAccessAuth...),
		GlobalActionAuth:   append([]string{}, data.GlobalActionAuth...),
		FolderID:           data.FolderID,
	}, cr.Spec.ForProvider.Meta})
	resp, err := e.client.EnvelopeUpdateWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update envelope %q", id), resp); err != nil {
		return err
	}
	return json.Unmarshal(resp.Body, &cr.Status.AtProvider)
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.Envelope) (managed.ExternalDelete, error) {
	id := meta.GetExternalName(cr)
	resp, err := e.client.EnvelopeDeleteWithResponse(ctx, documenso.EnvelopeDeleteJSONRequestBody{EnvelopeId: id})
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete envelope %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
