// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package folder

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"

	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"

	"github.com/Cliftonz/provider-documenso/apis/folder/v1alpha1"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
	"github.com/Cliftonz/provider-documenso/internal/controller/kit"
)

type external struct {
	client *documenso.ClientWithResponses
}

func (e *external) Observe(ctx context.Context, cr *v1alpha1.Folder) (managed.ExternalObservation, error) {
	id := meta.GetExternalName(cr)
	if id == "" {
		return managed.ExternalObservation{}, nil
	}
	o, err := e.find(ctx, id)
	if err != nil || o == nil {
		return managed.ExternalObservation{}, err
	}
	fp := &cr.Spec.ForProvider
	lateInitialized := fp.Type == nil || fp.Visibility == nil || fp.Pinned == nil
	fp.Type = cmp.Or(fp.Type, &o.Type)
	fp.Visibility = cmp.Or(fp.Visibility, &o.Visibility)
	fp.Pinned = cmp.Or(fp.Pinned, &o.Pinned)
	cr.Status.AtProvider = *o
	cr.SetConditions(xpv2.Available())
	return managed.ExternalObservation{
		ResourceExists:          true,
		ResourceUpToDate:        fp.Name == o.Name && kit.Value(fp.ParentID) == kit.Value(o.ParentID) && *fp.Visibility == o.Visibility && *fp.Pinned == o.Pinned,
		ResourceLateInitialized: lateInitialized,
	}, nil
}

func (e *external) find(ctx context.Context, id string) (*v1alpha1.FolderObservation, error) {
	perPage := float32(100)
	for page := float32(1); ; page++ {
		resp, err := e.client.FolderFindFoldersWithResponse(ctx, &documenso.FolderFindFoldersParams{Page: &page, PerPage: &perPage})
		if err != nil {
			return nil, err
		}
		if err := kit.CheckStatus("list folders", resp); err != nil {
			return nil, err
		}
		for _, f := range resp.JSON200.Data {
			if f.Id == id {
				return &v1alpha1.FolderObservation{
					ID:         f.Id,
					Name:       f.Name,
					ParentID:   kit.Optional(f.ParentId),
					Type:       string(f.Type),
					Visibility: string(f.Visibility),
					Pinned:     f.Pinned,
					UserID:     int(f.UserId),
					TeamID:     int(f.TeamId),
					CreatedAt:  f.CreatedAt,
					UpdatedAt:  f.UpdatedAt,
				}, nil
			}
		}
		if page >= resp.JSON200.TotalPages {
			return nil, nil
		}
	}
}

func (e *external) Create(ctx context.Context, cr *v1alpha1.Folder) (managed.ExternalCreation, error) {
	fp := cr.Spec.ForProvider
	resp, err := e.client.FolderCreateFolderWithResponse(ctx, documenso.FolderCreateFolderJSONRequestBody{
		Name:     fp.Name,
		ParentId: fp.ParentID,
		Type:     (*documenso.FolderCreateFolderJSONBodyType)(fp.Type),
	})
	if err != nil {
		return managed.ExternalCreation{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("create folder %q", fp.Name), resp); err != nil {
		return managed.ExternalCreation{}, err
	}
	meta.SetExternalName(cr, resp.JSON200.Id)
	return managed.ExternalCreation{}, nil
}

func (e *external) Update(ctx context.Context, cr *v1alpha1.Folder) (managed.ExternalUpdate, error) {
	id := meta.GetExternalName(cr)
	fp := cr.Spec.ForProvider
	body := documenso.FolderUpdateFolderJSONRequestBody{FolderId: id}
	body.Data.Name = &fp.Name
	body.Data.ParentId = kit.NullableOf[string](fp.ParentID)
	body.Data.Visibility = (*documenso.FolderUpdateFolderJSONBodyDataVisibility)(fp.Visibility)
	body.Data.Pinned = fp.Pinned
	resp, err := e.client.FolderUpdateFolderWithResponse(ctx, body)
	if err != nil {
		return managed.ExternalUpdate{}, err
	}
	if err := kit.CheckStatus(fmt.Sprintf("update folder %q", id), resp); err != nil {
		return managed.ExternalUpdate{}, err
	}
	return managed.ExternalUpdate{}, json.Unmarshal(resp.Body, &cr.Status.AtProvider)
}

func (e *external) Delete(ctx context.Context, cr *v1alpha1.Folder) (managed.ExternalDelete, error) {
	id := meta.GetExternalName(cr)
	resp, err := e.client.FolderDeleteFolderWithResponse(ctx, documenso.FolderDeleteFolderJSONRequestBody{FolderId: id})
	if err != nil {
		return managed.ExternalDelete{}, err
	}
	if kit.NotFound(resp) {
		return managed.ExternalDelete{}, nil
	}
	return managed.ExternalDelete{}, kit.CheckStatus(fmt.Sprintf("delete folder %q", id), resp)
}

func (e *external) Disconnect(context.Context) error {
	return nil
}
