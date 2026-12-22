/*
Copyright 2026 The Katalyst Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/resource"
	"sigs.k8s.io/yaml"
)

func TestKubeletMemoryReserveContract(t *testing.T) {
	for _, raw := range []string{`{}`, `{"systemKubeletMemoryReserveOverride":"0"}`, `{"systemKubeletMemoryReserveOverride":"10Gi"}`, `{"systemKubeletMemoryHardThresholdOverride":"0%"}`, `{"systemKubeletMemoryReserveOverride":"10Gi","systemKubeletMemoryHardThresholdOverride":"5%"}`} {
		var in MemoryPressureEvictionConfig
		require.NoError(t, json.Unmarshal([]byte(raw), &in))
		cp := in.DeepCopy()
		require.Equal(t, &in, cp)
		if in.SystemKubeletMemoryReserveOverride != nil {
			require.NotSame(t, in.SystemKubeletMemoryReserveOverride, cp.SystemKubeletMemoryReserveOverride)
			cp.SystemKubeletMemoryReserveOverride.Add(resource.MustParse("1Gi"))
			require.NotEqual(t, in.SystemKubeletMemoryReserveOverride.Value(), cp.SystemKubeletMemoryReserveOverride.Value())
		}
		if in.SystemKubeletMemoryHardThresholdOverride != nil {
			require.NotSame(t, in.SystemKubeletMemoryHardThresholdOverride, cp.SystemKubeletMemoryHardThresholdOverride)
			*cp.SystemKubeletMemoryHardThresholdOverride = "20Mi"
			require.NotEqual(t, *in.SystemKubeletMemoryHardThresholdOverride, *cp.SystemKubeletMemoryHardThresholdOverride)
		}
		out, err := json.Marshal(in)
		require.NoError(t, err)
		require.JSONEq(t, raw, string(out))
	}
	data, err := os.ReadFile("../../../../config/crd/bases/config.katalyst.kubewharf.io_adminqosconfigurations.yaml")
	require.NoError(t, err)
	var crd map[string]interface{}
	require.NoError(t, yaml.Unmarshal(data, &crd))
	for _, v := range crd["spec"].(map[string]interface{})["versions"].([]interface{}) {
		node := v.(map[string]interface{})["schema"].(map[string]interface{})["openAPIV3Schema"]
		for _, k := range []string{"spec", "config", "evictionConfig", "memoryPressureEvictionConfig"} {
			node = node.(map[string]interface{})["properties"].(map[string]interface{})[k]
		}
		props := node.(map[string]interface{})["properties"].(map[string]interface{})
		require.NotContains(t, props, "systemKubeletMemoryReserve")
		require.NotContains(t, props, "systemKubeletMemoryHardThreshold")
		require.Contains(t, props, "systemKubeletMemoryHardThresholdOverride")
		require.Equal(t, "string", props["systemKubeletMemoryHardThresholdOverride"].(map[string]interface{})["type"])
		require.NotContains(t, props["systemKubeletMemoryHardThresholdOverride"].(map[string]interface{}), "default")
		require.Contains(t, props, "systemKubeletMemoryReserveOverride")
		require.NotContains(t, props["systemKubeletMemoryReserveOverride"].(map[string]interface{}), "default")
		for _, k := range []string{"systemEvictionPolicy", "systemReclaimedEvictionPolicy"} {
			p, err := regexp.Compile(props[k].(map[string]interface{})["pattern"].(string))
			require.NoError(t, err)
			require.True(t, p.MatchString("kubelet-allocatable-memory || workload-mem-psi"))
		}
	}
}
