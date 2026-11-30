// SPDX-FileCopyrightText: The Fission Authors
//
// SPDX-License-Identifier: Apache-2.0

package otel

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	apiv1 "k8s.io/api/core/v1"
)

// The OTEL env lands in every function pod template; its order must not
// depend on the process environment's order.
func TestOtelEnvForContainerIsSorted(t *testing.T) {
	t.Setenv("OTEL_ZZZ_TEST", "1")
	t.Setenv("OTEL_AAA_TEST", "2")
	env := OtelEnvForContainer()
	assert.True(t, slices.IsSortedFunc(env, func(a, b apiv1.EnvVar) int { return strings.Compare(a.Name, b.Name) }))
	assert.GreaterOrEqual(t, len(env), 2)
}
