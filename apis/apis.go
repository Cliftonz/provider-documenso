// SPDX-FileCopyrightText: 2026 The provider-documenso authors
//
// SPDX-License-Identifier: Apache-2.0

package apis

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/Cliftonz/provider-documenso/apis/v1beta1"
)

var schemeBuilder = runtime.SchemeBuilder{
	v1beta1.SchemeBuilder.AddToScheme,
}

var AddToScheme = schemeBuilder.AddToScheme
