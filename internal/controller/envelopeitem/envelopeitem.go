// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package envelopeitem

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/textproto"
	"slices"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/Cliftonz/provider-documenso/apis/envelopeitem/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/controller/kit"
)

type external struct {
	kube   client.Client
	client *documenso.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.EnvelopeItem) (managed.ExternalObservation, error) {
	id := meta.GetExternalName(cr)
	if id == "" {
		return managed.ExternalObservation{}, nil
	}
	fp := &cr.Spec.ForProvider
	resp, err := e.client.EnvelopeGetWithResponse(ctx, fp.EnvelopeID)
	if err != nil {
		return managed.ExternalObservation{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalObservation{}, nil
	}
	if err := kit.CheckStatus(fmt.Sprintf("get envelope %q", fp.EnvelopeID), resp); err != nil {
		return managed.ExternalObservation{}, err
	}
	var envelope struct {
		DeletedAt     *string                            `json:"deletedAt"`
		EnvelopeItems []v1alpha1.EnvelopeItemObservation `json:"envelopeItems"`
	}
	if err := json.Unmarshal(resp.Body, &envelope); err != nil {
		return managed.ExternalObservation{}, err
	}
	i := slices.IndexFunc(envelope.EnvelopeItems, func(o v1alpha1.EnvelopeItemObservation) bool { return o.ID == id })
	if envelope.DeletedAt != nil || i < 0 {
		return managed.ExternalObservation{}, nil
	}
	o := envelope.EnvelopeItems[i]
	lateInitialized := fp.Title == nil || fp.Order == nil
	if fp.Title == nil {
		fp.Title = &o.Title
	}
	if fp.Order == nil {
		fp.Order = &o.Order
	}
	cr.Status.AtProvider = o
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        *fp.Title == o.Title && *fp.Order == o.Order,
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.EnvelopeItem) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	s := &corev1.Secret{}
	if err := e.kube.Get(ctx, types.NamespacedName{Namespace: cr.GetNamespace(), Name: fp.FileSecretRef.Name}, s); err != nil {
		return managed.ExternalCreation{}, err
	}
	payload := kit.MustJSON(map[string]string{"envelopeId": fp.EnvelopeID})
	contentType, body := mustMultipartUpload(payload, fp.FileSecretRef.Key, s.Data[fp.FileSecretRef.Key])
	resp, err := e.client.EnvelopeItemCreateManyWithBodyWithResponse(ctx, contentType, body)
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("upload %q into envelope %q", fp.FileSecretRef.Key, fp.EnvelopeID), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	meta.SetExternalName(cr, resp.JSON200.Data[0].Id)
	return managed.ExternalCreation{}, nil
}

func mustMultipartUpload(payload []byte, filename string, pdf []byte) (string, *bytes.Buffer) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", multipart.FileContentDisposition("files", filename))
	header.Set("Content-Type", "application/pdf")
	must(w.WriteField("payload", string(payload)))
	part, err := w.CreatePart(header)
	must(err)
	_, err = part.Write(pdf)
	must(err)
	must(w.Close())
	return w.FormDataContentType(), &body
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.EnvelopeItem) (managed.ExternalUpdate, error) {
	id := meta.GetExternalName(cr)
	fp := cr.Spec.ForProvider
	body := kit.MustJSON(map[string]any{
		"envelopeId": fp.EnvelopeID,
		"data":       []any{map[string]any{"envelopeItemId": id, "title": fp.Title, "order": fp.Order}},
	})
	resp, err := e.client.EnvelopeItemUpdateManyWithBodyWithResponse(ctx, "application/json", bytes.NewReader(body))
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, kit.CheckStatus(fmt.Sprintf("update envelope item %q", id), resp)
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.EnvelopeItem) (managed.ExternalDelete, error) {
	id := meta.GetExternalName(cr)
	resp, err := e.client.EnvelopeItemDeleteWithResponse(ctx, documenso.EnvelopeItemDeleteJSONRequestBody{EnvelopeId: cr.Spec.ForProvider.EnvelopeID, EnvelopeItemId: id})
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete envelope item %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
