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
	if fp.Type == "DOCUMENT" {
		remote.TemplateType = nil
	}
	lateInitialized := lateInitializeExceptFolderAndEmptyAuth(fp, remote)
	desired := *fp
	desired.Type, desired.FolderIDRef, desired.FolderIDSelector = "", nil, nil
	cr.Status.AtProvider = o
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        kit.SameJSON(desired, remote),
		ResourceLateInitialized: lateInitialized,
	}, nil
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
	p := cr.Spec.ForProvider
	p.FolderIDRef, p.FolderIDSelector, p.TemplateType = nil, nil, nil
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
	id := meta.GetExternalName(cr)
	data := cr.Spec.ForProvider
	data.Type, data.FolderIDRef, data.FolderIDSelector, data.Meta = "", nil, nil, nil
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
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update envelope %q", id), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, json.Unmarshal(resp.Body, &cr.Status.AtProvider)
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
