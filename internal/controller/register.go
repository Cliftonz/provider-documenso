// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/Cliftonz/provider-documenso/internal/controller/config"
)

func Setup(mgr ctrl.Manager, o controller.Options) error {
	return run(mgr, o, config.Setup)
}

func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	return run(mgr, o, config.SetupGated)
}

func run(mgr ctrl.Manager, o controller.Options, setups ...func(ctrl.Manager, controller.Options) error) error {
	for _, setup := range setups {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}
