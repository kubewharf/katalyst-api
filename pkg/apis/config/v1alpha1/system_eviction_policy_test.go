package v1alpha1

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestSystemEvictionPolicyRoundTripAndDeepCopy(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"systemEvictionPolicy":""}`,
		`{"systemEvictionPolicy":"workload-mem-psi && system-kswapd-steal"}`,
		`{"systemEvictionPolicy":"(workload-mem-psi && system-kswapd-steal) || disabled"}`,
	} {
		var in MemoryPressureEvictionConfig
		require.NoError(t, json.Unmarshal([]byte(raw), &in))
		copied := in.DeepCopy()
		require.Equal(t, in.SystemEvictionPolicy, copied.SystemEvictionPolicy)
		if in.SystemEvictionPolicy != nil {
			require.NotSame(t, in.SystemEvictionPolicy, copied.SystemEvictionPolicy)
		}
	}
}

func TestSystemEvictionPolicySchema(t *testing.T) {
	data, err := os.ReadFile("../../../../config/crd/bases/config.katalyst.kubewharf.io_adminqosconfigurations.yaml")
	require.NoError(t, err)
	data, err = yaml.YAMLToJSON(data)
	require.NoError(t, err)

	var crd struct {
		Spec struct {
			Versions []struct {
				Schema struct {
					OpenAPIV3Schema struct {
						Properties map[string]interface{} `json:"properties"`
					} `json:"openAPIV3Schema"`
				} `json:"schema"`
			} `json:"versions"`
		} `json:"spec"`
	}
	require.NoError(t, json.Unmarshal(data, &crd))

	var node interface{} = map[string]interface{}{"properties": crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties}
	for _, key := range []string{"spec", "config", "evictionConfig", "memoryPressureEvictionConfig", "systemEvictionPolicy"} {
		node = node.(map[string]interface{})["properties"].(map[string]interface{})[key]
		require.NotNil(t, node, key)
	}
	field := node.(map[string]interface{})
	require.Equal(t, "string", field["type"])
	require.Equal(t, float64(512), field["maxLength"])
	require.Equal(t, float64(1), field["minLength"])
	require.Contains(t, field["pattern"], "workload-mem-psi")
	require.NotContains(t, field, "default")

	// k8s 1.18 compatibility: a 1.18 apiserver rejects a CRD that carries
	// x-kubernetes-validations (CEL, only recognized from 1.23 alpha). The
	// expressive grammar checks therefore stay in the Core consumer and
	// the CRD keeps only OpenAPI v3 scalar keywords.
	require.NotContains(t, field, "x-kubernetes-validations")
	require.NotContains(t, field, "x-kubernetes-preserve-unknown-fields")
	// The apiserver compiles `pattern` with Go's RE2 engine, so the emitted
	// pattern must be RE2-valid on the 1.18 validation path.
	pattern := field["pattern"].(string)
	_, err = regexp.Compile(pattern)
	require.NoError(t, err, "pattern must compile with RE2")
	// A grammar-valid expression must pass the CRD pattern; a structurally
	// invalid one is only rejected by the agent-side parser.
	require.Regexp(t, pattern, "disabled")
	require.Regexp(t, pattern, "system-watermark")
	require.Regexp(t, pattern, "system-watermark || host-memory-psi")
	require.Regexp(t, pattern, "system-watermark && (workload-mem-psi || system-kswapd-steal)")
	require.Regexp(t, pattern, "(workload-mem-psi && system-kswapd-steal) || system-kswapd-steal")
}

func TestSystemReclaimedEvictionPolicyRoundTrip(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"systemReclaimedEvictionPolicy":""}`,
		`{"systemReclaimedEvictionPolicy":"   "}`,
		`{"systemReclaimedEvictionPolicy":"workload-mem-psi || system-watermark"}`,
		`{"systemEvictionPolicy":"disabled","systemReclaimedEvictionPolicy":"system-kswapd-steal && (system-watermark || workload-mem-psi)"}`,
	} {
		var in MemoryPressureEvictionConfig
		require.NoError(t, json.Unmarshal([]byte(raw), &in))
		out, err := json.Marshal(in.DeepCopy())
		require.NoError(t, err)
		require.JSONEq(t, raw, string(out))
	}
}

func TestSystemReclaimedEvictionPolicySchema(t *testing.T) {
	data, err := os.ReadFile("../../../../config/crd/bases/config.katalyst.kubewharf.io_adminqosconfigurations.yaml")
	require.NoError(t, err)
	var crd map[string]interface{}
	require.NoError(t, yaml.Unmarshal(data, &crd))
	versions := crd["spec"].(map[string]interface{})["versions"].([]interface{})
	for _, version := range versions {
		node := version.(map[string]interface{})["schema"].(map[string]interface{})["openAPIV3Schema"]
		for _, key := range []string{"spec", "config", "evictionConfig", "memoryPressureEvictionConfig"} {
			node = node.(map[string]interface{})["properties"].(map[string]interface{})[key]
			require.NotNil(t, node, key)
		}
		properties := node.(map[string]interface{})["properties"].(map[string]interface{})
		require.Contains(t, properties, "systemReclaimedEvictionPolicy")
		field := properties["systemReclaimedEvictionPolicy"].(map[string]interface{})
		require.Equal(t, "string", field["type"])
		require.Equal(t, float64(512), field["maxLength"])
		require.Equal(t, float64(1), field["minLength"])
		require.NotContains(t, field, "default")
		require.NotContains(t, field, "x-kubernetes-validations")
		pattern, err := regexp.Compile(field["pattern"].(string))
		require.NoError(t, err)
		require.True(t, pattern.MatchString("system-kswapd-steal && (system-watermark || workload-mem-psi)"))
		require.True(t, pattern.MatchString("disabled"))
		require.False(t, pattern.MatchString("unknown"))
		full := properties["systemEvictionPolicy"].(map[string]interface{})
		require.False(t, pattern.MatchString("host-memory-psi"))
		require.Regexp(t, full["pattern"], "host-memory-psi")
		require.NotContains(t, properties, "enableSystemWatermarkLowFree")
		require.NotContains(t, full["description"], "independently trigger reclaimed")
	}
}

func TestSystemReclaimedEvictionPolicyDeepCopy(t *testing.T) {
	full, reclaimed := "disabled", "system-watermark"
	in := &MemoryPressureEvictionConfig{SystemEvictionPolicy: &full, SystemReclaimedEvictionPolicy: &reclaimed}
	copied := in.DeepCopy()
	require.Equal(t, in, copied)
	require.NotSame(t, in.SystemReclaimedEvictionPolicy, copied.SystemReclaimedEvictionPolicy)
	*copied.SystemReclaimedEvictionPolicy = "workload-mem-psi"
	require.Equal(t, "system-watermark", *in.SystemReclaimedEvictionPolicy)
	require.Equal(t, "disabled", *in.SystemEvictionPolicy)
	require.Nil(t, (&MemoryPressureEvictionConfig{}).DeepCopy().SystemReclaimedEvictionPolicy)
}
