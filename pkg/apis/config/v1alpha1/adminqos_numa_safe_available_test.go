package v1alpha1

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestMemoryPressureEvictionReclaimableFactorRoundTrip(t *testing.T) {
	var config MemoryPressureEvictionConfig
	require.NoError(t, json.Unmarshal([]byte(`{"numaSafeReclaimableFactor":0}`), &config))
	copied := config.DeepCopy()
	require.NotNil(t, copied.NumaSafeReclaimableFactor)
	require.NotSame(t, config.NumaSafeReclaimableFactor, copied.NumaSafeReclaimableFactor)
	data, err := json.Marshal(copied)
	require.NoError(t, err)
	require.JSONEq(t, `{"numaSafeReclaimableFactor":0}`, string(data))
}

func TestMemoryPressureEvictionConfigDeepCopyNumaSafeAvailableGate(t *testing.T) {
	enabled := true
	scale := 1.5
	times := 3
	fast := metav1.Duration{Duration: time.Second}
	normal := metav1.Duration{Duration: 5 * time.Second}
	original := &MemoryPressureEvictionConfig{
		NumaSafeAvailableEvictionGateEnabled: &enabled,
		NumaSafeAvailableScaleFactor:         &scale,
		NumaSafeAvailableConsecutiveTimes:    &times,
		NumaSafeAvailableFastSamplePeriod:    &fast,
		NumaSafeAvailableNormalSamplePeriod:  &normal,
	}

	copied := original.DeepCopy()
	require.NotSame(t, original.NumaSafeAvailableEvictionGateEnabled, copied.NumaSafeAvailableEvictionGateEnabled)
	require.NotSame(t, original.NumaSafeAvailableScaleFactor, copied.NumaSafeAvailableScaleFactor)
	require.NotSame(t, original.NumaSafeAvailableConsecutiveTimes, copied.NumaSafeAvailableConsecutiveTimes)
	require.NotSame(t, original.NumaSafeAvailableFastSamplePeriod, copied.NumaSafeAvailableFastSamplePeriod)
	require.NotSame(t, original.NumaSafeAvailableNormalSamplePeriod, copied.NumaSafeAvailableNormalSamplePeriod)
	require.Equal(t, enabled, *copied.NumaSafeAvailableEvictionGateEnabled)
	require.Equal(t, scale, *copied.NumaSafeAvailableScaleFactor)
	require.Equal(t, times, *copied.NumaSafeAvailableConsecutiveTimes)
	require.Equal(t, fast.Duration, copied.NumaSafeAvailableFastSamplePeriod.Duration)
	require.Equal(t, normal.Duration, copied.NumaSafeAvailableNormalSamplePeriod.Duration)
}
