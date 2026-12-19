/*
Copyright 2022 The Katalyst Authors.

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
	"k8s.io/kube-openapi/pkg/validation/spec"
	"k8s.io/kube-openapi/pkg/validation/strfmt"
	"k8s.io/kube-openapi/pkg/validation/validate"
	"sigs.k8s.io/yaml"
)

func TestNumaMemCompactDropCacheConfig(t *testing.T) {
	t.Parallel()
	for _, enabled := range []bool{false, true} {
		for _, value := range []int64{1, 2, 3} {
			in := &NumaMemCompactConfig{
				EnableNumaMemCompactDropCache: &enabled,
				NumaMemCompactDropCacheValue:  &value,
			}
			data, err := json.Marshal(in)
			require.NoError(t, err)
			var out NumaMemCompactConfig
			require.NoError(t, json.Unmarshal(data, &out))
			require.Equal(t, in, &out)
			copied := in.DeepCopy()
			require.NotSame(t, in.EnableNumaMemCompactDropCache, copied.EnableNumaMemCompactDropCache)
			require.NotSame(t, in.NumaMemCompactDropCacheValue, copied.NumaMemCompactDropCacheValue)
			require.Equal(t, in, copied)
		}
	}

	data, err := json.Marshal(&NumaMemCompactConfig{})
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(data))
	var omitted NumaMemCompactConfig
	require.NoError(t, json.Unmarshal(data, &omitted))
	require.Nil(t, omitted.EnableNumaMemCompactDropCache)
	require.Nil(t, omitted.NumaMemCompactDropCacheValue)
}

func TestNumaMemCompactDropCacheSchema(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../../config/crd/bases/config.katalyst.kubewharf.io_adminqosconfigurations.yaml")
	require.NoError(t, err)
	jsonData, err := yaml.YAMLToJSON(data)
	require.NoError(t, err)
	var crd struct {
		Spec struct {
			Versions []struct {
				Schema struct {
					OpenAPIV3Schema spec.Schema `json:"openAPIV3Schema"`
				} `json:"schema"`
			} `json:"versions"`
		} `json:"spec"`
	}
	require.NoError(t, json.Unmarshal(jsonData, &crd))
	require.NotEmpty(t, crd.Spec.Versions)
	schema := crd.Spec.Versions[0].Schema.OpenAPIV3Schema
	for _, field := range []string{"spec", "config", "qrmPluginConfig", "memoryPluginConfig", "numaMemCompactConfig"} {
		property, ok := schema.Properties[field]
		require.True(t, ok, "missing schema property %s", field)
		schema = property
	}
	enabledSchema, ok := schema.Properties["enableNumaMemCompactDropCache"]
	require.True(t, ok)
	require.Contains(t, enabledSchema.Type, "boolean")
	valueSchema, ok := schema.Properties["numaMemCompactDropCacheValue"]
	require.True(t, ok)
	require.Contains(t, valueSchema.Type, "integer")
	require.Equal(t, "int64", valueSchema.Format)
	// Omitted fields must remain unset so the agent's startup defaults continue to apply.
	require.Nil(t, enabledSchema.Default)
	require.Nil(t, valueSchema.Default)
	require.NotContains(t, schema.Required, "enableNumaMemCompactDropCache")
	require.NotContains(t, schema.Required, "numaMemCompactDropCacheValue")
	require.ElementsMatch(t, []interface{}{float64(1), float64(2), float64(3)}, valueSchema.Enum)

	validator := validate.NewSchemaValidator(&schema, nil, "numaMemCompactConfig", strfmt.Default)
	for _, tt := range []struct {
		name    string
		payload string
		valid   bool
	}{
		{name: "omitted", payload: `{}`, valid: true},
		{name: "disabled", payload: `{"enableNumaMemCompactDropCache":false}`, valid: true},
		{name: "page cache", payload: `{"enableNumaMemCompactDropCache":true,"numaMemCompactDropCacheValue":1}`, valid: true},
		{name: "slab", payload: `{"numaMemCompactDropCacheValue":2}`, valid: true},
		{name: "both", payload: `{"numaMemCompactDropCacheValue":3}`, valid: true},
		{name: "negative", payload: `{"numaMemCompactDropCacheValue":-1}`},
		{name: "zero", payload: `{"numaMemCompactDropCacheValue":0}`},
		{name: "above range", payload: `{"numaMemCompactDropCacheValue":4}`},
		{name: "extra bits", payload: `{"numaMemCompactDropCacheValue":7}`},
		{name: "fraction", payload: `{"numaMemCompactDropCacheValue":1.5}`},
		{name: "string", payload: `{"numaMemCompactDropCacheValue":"1"}`},
		{name: "invalid while disabled", payload: `{"enableNumaMemCompactDropCache":false,"numaMemCompactDropCacheValue":4}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var config interface{}
			require.NoError(t, json.Unmarshal([]byte(tt.payload), &config))
			result := validator.Validate(config)
			require.Equal(t, tt.valid, result.IsValid(), "validation errors: %v", result.Errors)
		})
	}
}
