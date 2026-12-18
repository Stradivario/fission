// SPDX-FileCopyrightText: The Fission Authors
//
// SPDX-License-Identifier: Apache-2.0

package newdeploy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

// A background create (reconcile after an executor restart, adopt) must keep a
// scale-to-zero function at zero: forcing one pod woke sleeping functions and,
// when their backends slept too, looped create -> specialize timeout ->
// cleanup -> create.
func TestBackgroundCreateKeepsScaleToZeroAtZero(t *testing.T) {
	t.Parallel()

	t.Run("missing deployment is created at zero without waiting", func(t *testing.T) {
		t.Parallel()
		deploy := newTestNewDeploy(t)
		fn := newTestNewDeployFunction()
		ctx := withBackgroundCreate(t.Context())

		depl, err := deploy.createOrGetDeployment(ctx, fn, newTestNewDeployEnv(), "fn-depl", map[string]string{}, map[string]string{}, "default")
		require.NoError(t, err)
		require.NotNil(t, depl.Spec.Replicas)
		assert.Equal(t, int32(0), *depl.Spec.Replicas)
	})

	t.Run("existing deployment at zero is not scaled up", func(t *testing.T) {
		t.Parallel()
		deploy := newTestNewDeploy(t)
		deploy.instanceID = "current"
		_, err := deploy.kubernetesClient.AppsV1().Deployments("default").Create(t.Context(), &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:        "fn-depl",
				Namespace:   "default",
				Annotations: map[string]string{"executorInstanceId": "current"},
			},
			Spec: appsv1.DeploymentSpec{Replicas: ptr.To(int32(0))},
		}, metav1.CreateOptions{})
		require.NoError(t, err)

		depl, err := deploy.createOrGetDeployment(withBackgroundCreate(t.Context()), newTestNewDeployFunction(), newTestNewDeployEnv(), "fn-depl", map[string]string{}, map[string]string{}, "default")
		require.NoError(t, err)
		assert.Equal(t, int32(0), *depl.Spec.Replicas)
	})

	t.Run("only a marked context is background", func(t *testing.T) {
		t.Parallel()
		assert.False(t, isBackgroundCreate(t.Context()))
		assert.True(t, isBackgroundCreate(withBackgroundCreate(t.Context())))
	})
}
