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
	"os"
	"reflect"
	"testing"

	"sigs.k8s.io/yaml"
)

func TestMemoryEvictionRankingSchema(t *testing.T) {
	data, err := os.ReadFile("../../../../config/crd/bases/config.katalyst.kubewharf.io_adminqosconfigurations.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]interface{}
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	spec := manifest["spec"].(map[string]interface{})
	version := spec["versions"].([]interface{})[0].(map[string]interface{})
	schema := version["schema"].(map[string]interface{})["openAPIV3Schema"].(map[string]interface{})
	for _, key := range []string{"spec", "config", "evictionConfig", "memoryPressureEvictionConfig"} {
		schema = schema["properties"].(map[string]interface{})[key].(map[string]interface{})
	}
	for field, want := range map[string][]interface{}{
		"systemEvictionRankingMetrics": {"qos.pod", "priority.pod", "sale_mode.pod", "mem.usage.container", "native.qos.pod", "owner.pod"},
		"numaEvictionRankingMetrics":   {"qos.pod", "priority.pod", "sale_mode.pod", "mem.total.numa.container", "native.qos.pod"},
	} {
		ranking := schema["properties"].(map[string]interface{})[field].(map[string]interface{})
		enum := ranking["items"].(map[string]interface{})["enum"].([]interface{})
		if !reflect.DeepEqual(want, enum) {
			t.Errorf("%s enum: got %v, want %v", field, enum, want)
		}
		if ranking["minItems"] != float64(1) {
			t.Errorf("%s must reject empty ranking lists", field)
		}
	}
}
