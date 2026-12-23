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
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestSystemWatermarkFactorContract(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{`{}`, `{"systemWatermarkReclaimedReclaimableFactor":0}`, `{"systemWatermarkReclaimedReclaimableFactor":0.25,"systemWatermarkFullReclaimableFactor":0.5}`, `{"systemWatermarkReclaimedReclaimableFactor":0.75,"systemWatermarkFullReclaimableFactor":0.25}`} {
		var in MemoryPressureEvictionConfig
		require.NoError(t, json.Unmarshal([]byte(raw), &in))
		copy := in.DeepCopy()
		require.Equal(t, &in, copy)
		if in.SystemWatermarkReclaimedReclaimableFactor != nil {
			require.NotSame(t, in.SystemWatermarkReclaimedReclaimableFactor, copy.SystemWatermarkReclaimedReclaimableFactor)
			*copy.SystemWatermarkReclaimedReclaimableFactor = 0.9
			require.NotEqual(t, *in.SystemWatermarkReclaimedReclaimableFactor, *copy.SystemWatermarkReclaimedReclaimableFactor)
		}
		if in.SystemWatermarkFullReclaimableFactor != nil {
			require.NotSame(t, in.SystemWatermarkFullReclaimableFactor, copy.SystemWatermarkFullReclaimableFactor)
			*copy.SystemWatermarkFullReclaimableFactor = 1
			require.NotEqual(t, *in.SystemWatermarkFullReclaimableFactor, *copy.SystemWatermarkFullReclaimableFactor)
		}
		out, err := json.Marshal(in)
		require.NoError(t, err)
		require.JSONEq(t, raw, string(out))
	}
	data, err := os.ReadFile("../../../../config/crd/bases/config.katalyst.kubewharf.io_adminqosconfigurations.yaml")
	require.NoError(t, err)
	var crd map[string]interface{}
	require.NoError(t, yaml.Unmarshal(data, &crd))
	for _, version := range crd["spec"].(map[string]interface{})["versions"].([]interface{}) {
		node := version.(map[string]interface{})["schema"].(map[string]interface{})["openAPIV3Schema"]
		for _, key := range []string{"spec", "config", "evictionConfig", "memoryPressureEvictionConfig"} {
			node = node.(map[string]interface{})["properties"].(map[string]interface{})[key]
		}
		props := node.(map[string]interface{})["properties"].(map[string]interface{})
		for _, key := range []string{"systemWatermarkReclaimedReclaimableFactor", "systemWatermarkFullReclaimableFactor"} {
			field := props[key].(map[string]interface{})
			require.Equal(t, "number", field["type"])
			require.EqualValues(t, 0, field["minimum"])
			require.EqualValues(t, 1, field["maximum"])
			require.NotContains(t, field, "default")
		}
	}
}
