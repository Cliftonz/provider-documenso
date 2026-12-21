// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package kit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strconv"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/crossplane/crossplane-runtime/v2/pkg/statemetrics"
	"github.com/oapi-codegen/nullable"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/Cliftonz/provider-documenso/internal/clients"
	"github.com/Cliftonz/provider-documenso/internal/clients/documenso"
)

type NewExternal[T resource.ModernManaged] func(c *documenso.ClientWithResponses) managed.TypedExternalClient[T]

func Setup[T resource.ModernManaged](mgr ctrl.Manager, o controller.Options, gvk schema.GroupVersionKind, mg T, list resource.ManagedList, newExternal NewExternal[T]) error {
	name := managed.ControllerName(gvk.GroupKind().String())

	opts := []managed.ReconcilerOption{
		managed.WithTypedExternalConnector[T](connector(mgr.GetClient(), newExternal)),
		managed.WithInitializers(),
		managed.WithLogger(o.Logger.WithValues("controller", name)),
		managed.WithPollInterval(o.PollInterval),
		managed.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name))), //nolint:staticcheck // crossplane-runtime has not adopted the new events API
		managed.WithMetricRecorder(o.MetricOptions.MRMetrics),
	}
	if o.Features.Enabled(feature.EnableBetaManagementPolicies) {
		opts = append(opts, managed.WithManagementPolicies())
	}
	if o.Features.Enabled(feature.EnableAlphaChangeLogs) {
		opts = append(opts, managed.WithChangeLogger(o.ChangeLogOptions.ChangeLogger))
	}

	if err := mgr.Add(statemetrics.NewMRStateRecorder(mgr.GetClient(), o.Logger, o.MetricOptions.MRStateMetrics, list, o.MetricOptions.PollStateMetricInterval)); err != nil {
		return err
	}

	r := managed.NewReconciler(mgr, resource.ManagedKind(gvk), opts...)

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		WithEventFilter(resource.DesiredStateChanged()).
		For(mg).
		Complete(ratelimiter.NewReconciler(name, r, o.GlobalRateLimiter))
}

func SetupGated[T resource.ModernManaged](mgr ctrl.Manager, o controller.Options, gvk schema.GroupVersionKind, mg T, list resource.ManagedList, newExternal NewExternal[T]) error {
	o.Gate.Register(func() {
		if err := Setup(mgr, o, gvk, mg, list, newExternal); err != nil {
			mgr.GetLogger().Error(err, "unable to setup reconciler", "gvk", gvk.String())
		}
	}, gvk)
	return nil
}

func connector[T resource.ModernManaged](kube client.Client, newExternal NewExternal[T]) managed.TypedExternalConnectorFn[T] {
	return func(ctx context.Context, mg T) (managed.TypedExternalClient[T], error) {
		dc, err := clients.NewClient(ctx, kube, mg)
		if err != nil {
			return nil, err
		}
		return newExternal(dc), nil
	}
}

type response interface {
	StatusCode() int
	Status() string
	GetBody() []byte
}

func CheckStatus(action string, resp response) error {
	if resp.StatusCode() >= http.StatusOK && resp.StatusCode() < http.StatusMultipleChoices {
		return nil
	}
	return fmt.Errorf("cannot %s: %s: %s", action, resp.Status(), resp.GetBody())
}

func NotFound(resp interface{ StatusCode() int }) bool {
	return resp.StatusCode() == http.StatusNotFound
}

func Value[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

func NullableOf[T ~string](s *string) nullable.Nullable[T] {
	if Value(s) == "" {
		return nullable.NewNullNullable[T]()
	}
	return nullable.NewNullableWithValue(T(*s))
}

func Optional[T ~string](n nullable.Nullable[T]) *string {
	v, err := n.Get()
	if err != nil || v == "" {
		return nil
	}
	s := string(v)
	return &s
}

func MustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func MustConvert[T any](v any) T {
	var t T
	if err := json.Unmarshal(MustJSON(v), &t); err != nil {
		panic(err)
	}
	return t
}

func LateInitialize[T any](spec *T, observed T) bool {
	merged := MustConvert[T](observed)
	if err := json.Unmarshal(MustJSON(spec), &merged); err != nil {
		panic(err)
	}
	changed := !SameJSON(*spec, merged)
	*spec = merged
	return changed
}

func SameJSON(a, b any) bool {
	return bytes.Equal(MustJSON(a), MustJSON(b))
}

func ExactIDPath(id int) documenso.RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		req.URL.Path = path.Join(path.Dir(req.URL.Path), strconv.Itoa(id))
		return nil
	}
}

func EnvelopeFrozen(ctx context.Context, c *documenso.ClientWithResponses, id string) (bool, error) {
	resp, err := c.EnvelopeGetWithResponse(ctx, id)
	if err != nil {
		return false, err
	}
	if NotFound(resp) {
		return true, nil
	}
	if err := CheckStatus(fmt.Sprintf("get envelope %q", id), resp); err != nil {
		return false, err
	}
	var e struct {
		CompletedAt *string `json:"completedAt"`
		DeletedAt   *string `json:"deletedAt"`
	}
	if err := json.Unmarshal(resp.Body, &e); err != nil {
		return false, err
	}
	return e.CompletedAt != nil || e.DeletedAt != nil, nil
}
