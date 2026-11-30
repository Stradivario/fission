// SPDX-FileCopyrightText: The Fission Authors
//
// SPDX-License-Identifier: Apache-2.0

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiv1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

func fetcherWith(req string) apiv1.Container {
	return apiv1.Container{
		Name: "fetcher",
		Resources: apiv1.ResourceRequirements{
			Requests: apiv1.ResourceList{apiv1.ResourceMemory: resource.MustParse(req)},
		},
		VolumeMounts: []apiv1.VolumeMount{{Name: "userfunc", MountPath: "/userfunc"}},
	}
}

// A merge must never write into its inputs: the dst is the executor's shared
// fetcher defaults, the src the informer-cached Environment. Writing into
// them leaked one function's resources into the next one built.
func TestMergeContainerLeavesInputsAlone(t *testing.T) {
	t.Parallel()
	dst := fetcherWith("16Mi")
	src := apiv1.Container{
		Name: "fetcher",
		Resources: apiv1.ResourceRequirements{
			Requests: apiv1.ResourceList{apiv1.ResourceMemory: resource.MustParse("10Mi")},
			Limits:   apiv1.ResourceList{apiv1.ResourceMemory: resource.MustParse("512Mi")},
		},
		VolumeMounts: []apiv1.VolumeMount{{Name: "extra", MountPath: "/extra"}},
	}
	dstBefore, srcBefore := dst.DeepCopy(), src.DeepCopy()

	out, err := MergeContainer(&dst, &src)
	require.NoError(t, err)
	assert.Equal(t, "512Mi", out.Resources.Limits.Memory().String())
	assert.Equal(t, "10Mi", out.Resources.Requests.Memory().String())

	assert.Equal(t, dstBefore, &dst, "dst was modified")
	assert.Equal(t, srcBefore, &src, "src was modified")

	// the result owns its maps: changing it must not reach src
	out.Resources.Limits[apiv1.ResourceMemory] = resource.MustParse("1Gi")
	assert.Equal(t, "512Mi", src.Resources.Limits.Memory().String())
}

func TestMergePodSpecIsDeterministicAndPure(t *testing.T) {
	t.Parallel()
	build := func() *apiv1.PodSpec {
		return &apiv1.PodSpec{Containers: []apiv1.Container{{Name: "runtime"}, fetcherWith("16Mi")}}
	}
	env := &apiv1.PodSpec{Containers: []apiv1.Container{
		{Name: "runtime"},
		{Name: "fetcher", Resources: apiv1.ResourceRequirements{
			Limits: apiv1.ResourceList{apiv1.ResourceMemory: resource.MustParse("256Mi")},
		}},
		{Name: "sidecar"},
	}}
	envBefore := env.DeepCopy()

	first, err := MergePodSpec(build(), env)
	require.NoError(t, err)
	for range 50 {
		next, err := MergePodSpec(build(), env)
		require.NoError(t, err)
		require.Equal(t, first, next, "the same inputs produced a different pod spec")
	}
	names := []string{}
	for _, c := range first.Containers {
		names = append(names, c.Name)
	}
	assert.Equal(t, []string{"runtime", "fetcher", "sidecar"}, names, "first-seen container order")
	assert.Equal(t, envBefore, env, "the environment's podspec was modified")
}
