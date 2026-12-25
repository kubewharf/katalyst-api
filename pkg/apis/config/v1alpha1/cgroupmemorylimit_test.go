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
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/kube-openapi/pkg/validation/spec"
	"k8s.io/kube-openapi/pkg/validation/strfmt"
	"k8s.io/kube-openapi/pkg/validation/validate"
	"sigs.k8s.io/yaml"
)

func TestCgroupMemoryLimitConfigRoundTripAndDeepCopy(t *testing.T) {
	t.Parallel()
	enabled := true
	entryEnabled := false
	behavior := CgroupMemoryLimitDisableReset
	reserved := resource.MustParse("120Gi")
	reservedRatio := 0.08
	memMax := resource.MustParse("1200Gi")
	memMaxRatio := 0.9
	highMargin := resource.MustParse("32Gi")
	highRatio := 0.97
	minMax := resource.MustParse("64Gi")
	wsMargin := resource.MustParse("16Gi")
	maxShrink := resource.MustParse("32Gi")

	in := &CgroupMemoryLimitConfig{
		Enable: &enabled,
		Entries: []CgroupMemoryLimitEntry{
			{
				CgroupPath:             "/workloads",
				Enable:                 &entryEnabled,
				DisableBehavior:        &behavior,
				ReservedMemory:         &reserved,
				ReservedMemoryRatio:    &reservedRatio,
				MemoryMax:              &memMax,
				MemoryMaxRatio:         &memMaxRatio,
				MemoryHighMargin:       &highMargin,
				MemoryHighRatio:        &highRatio,
				MinMemoryMax:           &minMax,
				WorkingSetMargin:       &wsMargin,
				MaxShrinkBytesPerCycle: &maxShrink,
			},
		},
	}

	data, err := json.Marshal(in)
	require.NoError(t, err)
	var out CgroupMemoryLimitConfig
	require.NoError(t, json.Unmarshal(data, &out))
	require.True(t, *out.Enable)
	require.Len(t, out.Entries, 1)
	require.Equal(t, "/workloads", out.Entries[0].CgroupPath)
	require.False(t, *out.Entries[0].Enable)
	require.Equal(t, CgroupMemoryLimitDisableReset, *out.Entries[0].DisableBehavior)
	require.Equal(t, reserved.Value(), out.Entries[0].ReservedMemory.Value())
	require.Equal(t, reservedRatio, *out.Entries[0].ReservedMemoryRatio)
	require.Equal(t, memMax.Value(), out.Entries[0].MemoryMax.Value())
	require.Equal(t, memMaxRatio, *out.Entries[0].MemoryMaxRatio)
	require.Equal(t, highMargin.Value(), out.Entries[0].MemoryHighMargin.Value())
	require.Equal(t, highRatio, *out.Entries[0].MemoryHighRatio)
	require.Equal(t, minMax.Value(), out.Entries[0].MinMemoryMax.Value())
	require.Equal(t, wsMargin.Value(), out.Entries[0].WorkingSetMargin.Value())
	require.Equal(t, maxShrink.Value(), out.Entries[0].MaxShrinkBytesPerCycle.Value())

	copied := in.DeepCopy()
	require.NotSame(t, in.Enable, copied.Enable)
	require.NotSame(t, &in.Entries[0], &copied.Entries[0])
	require.NotSame(t, in.Entries[0].Enable, copied.Entries[0].Enable)
	require.NotSame(t, in.Entries[0].DisableBehavior, copied.Entries[0].DisableBehavior)
	require.NotSame(t, in.Entries[0].ReservedMemory, copied.Entries[0].ReservedMemory)
	require.NotSame(t, in.Entries[0].ReservedMemoryRatio, copied.Entries[0].ReservedMemoryRatio)
	require.NotSame(t, in.Entries[0].MemoryMax, copied.Entries[0].MemoryMax)
	require.NotSame(t, in.Entries[0].MemoryMaxRatio, copied.Entries[0].MemoryMaxRatio)
	require.NotSame(t, in.Entries[0].MemoryHighMargin, copied.Entries[0].MemoryHighMargin)
	require.NotSame(t, in.Entries[0].MemoryHighRatio, copied.Entries[0].MemoryHighRatio)
	require.NotSame(t, in.Entries[0].MinMemoryMax, copied.Entries[0].MinMemoryMax)
	require.NotSame(t, in.Entries[0].WorkingSetMargin, copied.Entries[0].WorkingSetMargin)
	require.NotSame(t, in.Entries[0].MaxShrinkBytesPerCycle, copied.Entries[0].MaxShrinkBytesPerCycle)

	*copied.Enable = false
	*copied.Entries[0].DisableBehavior = CgroupMemoryLimitDisableKeep
	copied.Entries[0].ReservedMemory.Set(1)
	require.True(t, *in.Enable)
	require.Equal(t, CgroupMemoryLimitDisableReset, *in.Entries[0].DisableBehavior)
	require.Equal(t, reserved.Value(), in.Entries[0].ReservedMemory.Value())

	emptyData, err := json.Marshal(&CgroupMemoryLimitConfig{})
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(emptyData))
	var omitted CgroupMemoryLimitConfig
	require.NoError(t, json.Unmarshal(emptyData, &omitted))
	require.Nil(t, omitted.Enable)
	require.Nil(t, omitted.Entries)
}

func TestCgroupMemoryLimitConfigSchema(t *testing.T) {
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
	for _, field := range []string{"spec", "config", "advisorConfig", "memoryAdvisorConfig", "cgroupMemoryLimitConfig"} {
		property, ok := schema.Properties[field]
		require.True(t, ok, "missing schema property %s", field)
		schema = property
	}
	require.Nil(t, schema.Properties["enable"].Default)
	entrySchema := schema.Properties["entries"].Items.Schema
	require.Contains(t, entrySchema.Required, "cgroupPath")
	require.Nil(t, entrySchema.Properties["disableBehavior"].Default)
	require.ElementsMatch(t, []interface{}{"keep", "reset"}, entrySchema.Properties["disableBehavior"].Enum)

	validator := validate.NewSchemaValidator(&schema, nil, "cgroupMemoryLimitConfig", strfmt.Default)
	for _, tt := range []struct {
		name    string
		payload string
		valid   bool
	}{
		{name: "omitted", payload: `{}`, valid: true},
		{name: "valid entry", payload: `{"enable":true,"entries":[{"cgroupPath":"/workloads","disableBehavior":"keep","reservedMemory":"120Gi","reservedMemoryRatio":0.08,"memoryHighMargin":"32Gi","memoryHighRatio":0.97,"minMemoryMax":"64Gi","workingSetMargin":"16Gi","maxShrinkBytesPerCycle":"32Gi"}]}`, valid: true},
		{name: "missing cgroupPath", payload: `{"enable":true,"entries":[{"reservedMemory":"10Gi"}]}`},
		{name: "invalid disableBehavior", payload: `{"entries":[{"cgroupPath":"/workloads","disableBehavior":"drop"}]}`},
		{name: "reservedMemoryRatio below 0", payload: `{"entries":[{"cgroupPath":"/workloads","reservedMemoryRatio":-0.1}]}`},
		{name: "reservedMemoryRatio above 1", payload: `{"entries":[{"cgroupPath":"/workloads","reservedMemoryRatio":1.1}]}`},
		{name: "memoryMaxRatio above 1", payload: `{"entries":[{"cgroupPath":"/workloads","memoryMaxRatio":1.5}]}`},
		{name: "memoryHighRatio below 0", payload: `{"entries":[{"cgroupPath":"/workloads","memoryHighRatio":-0.01}]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var config interface{}
			require.NoError(t, json.Unmarshal([]byte(tt.payload), &config))
			result := validator.Validate(config)
			require.Equal(t, tt.valid, result.IsValid(), "validation errors: %v", result.Errors)
		})
	}
}
