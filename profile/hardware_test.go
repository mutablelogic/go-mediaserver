package profile_test

import (
	"testing"

	// Packages
	hardware "github.com/mutablelogic/go-media/hardware"
	profile "github.com/mutablelogic/go-mediaserver/profile"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Hardware_001(t *testing.T) {
	// The default is the one which go-media opens. There may be none, such as in CI.
	manager := test.NewProfileManager(t)
	list, err := manager.ListHardware(t.Context(), schema.HardwareListRequest{IsDefault: types.Ptr(true)})
	require.NoError(t, err)
	device, err := hardware.Default()
	if err != nil {
		assert.Empty(t, list.Body)
		return
	}
	defer device.Close()
	if assert.Len(t, list.Body, 1) {
		assert.Equal(t, device.Info().Type.String(), list.Body[0].Type)
		assert.Equal(t, device.Info().Device, list.Body[0].Device)
	}
}

func Test_Hardware_002(t *testing.T) {
	// It's detected once, sorted by type, and filtered
	var calls int
	manager := test.NewProfileManager(t, profile.WithHardware(func() []hardware.Info {
		calls++
		return []hardware.Info{
			{Type: hardware.VideoToolbox},
			{Type: hardware.CUDA, Device: "0", Description: "One"},
			{Type: hardware.CUDA, Device: "1", Description: "Two"},
		}
	}))
	assert.Zero(t, calls)
	list, err := manager.ListHardware(t.Context(), schema.HardwareListRequest{})
	require.NoError(t, err)
	assert.EqualValues(t, 3, list.Count)
	var names []string
	for _, h := range list.Body {
		names = append(names, h.Type+h.Device)
	}
	assert.Equal(t, []string{"cuda0", "cuda1", "videotoolbox"}, names)

	list, err = manager.ListHardware(t.Context(), schema.HardwareListRequest{Type: types.Ptr("cuda")})
	require.NoError(t, err)
	assert.Len(t, list.Body, 2)
	list, err = manager.ListHardware(t.Context(), schema.HardwareListRequest{Type: types.Ptr("abacus")})
	require.NoError(t, err)
	assert.NotNil(t, list.Body)
	assert.Empty(t, list.Body)
	assert.Equal(t, 1, calls)
}

func Test_Hardware_003(t *testing.T) {
	// The default is of the first preferred type which has a GPU
	preferred := []hardware.Type{hardware.CUDA, hardware.VAAPI, hardware.Vulkan}
	for name, test := range map[string]struct {
		infos []hardware.Info
		want  int // Or -1 for none
	}{
		"none":      {nil, -1},
		"first":     {[]hardware.Info{{Type: hardware.CUDA, Device: "0"}, {Type: hardware.CUDA, Device: "1"}}, 0},
		"order":     {[]hardware.Info{{Type: hardware.Vulkan}, {Type: hardware.VAAPI}}, 1},
		"software":  {[]hardware.Info{{Type: hardware.VAAPI, Software: true}, {Type: hardware.Vulkan}}, 1},
		"only cpu":  {[]hardware.Info{{Type: hardware.Vulkan, Software: true}}, -1},
		"elsewhere": {[]hardware.Info{{Type: hardware.VideoToolbox}}, -1},
	} {
		t.Run(name, func(t *testing.T) {
			list := profile.HardwareList(test.infos, preferred)
			require.Len(t, list, len(test.infos))
			for i, h := range list {
				assert.Equal(t, i == test.want, h.IsDefault, i)
				assert.Equal(t, test.infos[i].Software, h.IsSoftware)
			}
		})
	}
}
