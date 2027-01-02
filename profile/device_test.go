package profile_test

import (
	"slices"
	"strings"
	"sync"
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	profile "github.com/mutablelogic/go-mediaserver/profile"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Device_001(t *testing.T) {
	// Each filter has only those which match. There may be no devices, such as
	// in CI.
	manager := test.NewProfileManager(t)
	all, err := manager.ListDevices(t.Context(), schema.DeviceListRequest{})
	require.NoError(t, err)
	assert.NotNil(t, all.Body)
	assert.Len(t, all.Body, int(all.Count))
	assert.True(t, slices.IsSortedFunc(all.Body, func(a, b gomedia.Device) int {
		return strings.Compare(a.Name, b.Name)
	}))

	type filter struct {
		req   schema.DeviceListRequest
		match func(gomedia.Device) bool
	}
	tests := map[string]filter{
		"audio":  {schema.DeviceListRequest{Type: types.Ptr(gomedia.Audio)}, func(d gomedia.Device) bool { return slices.Contains(d.MediaTypes, "audio") }},
		"video":  {schema.DeviceListRequest{Type: types.Ptr(gomedia.Video)}, func(d gomedia.Device) bool { return slices.Contains(d.MediaTypes, "video") }},
		"input":  {schema.DeviceListRequest{IsInput: types.Ptr(true)}, func(d gomedia.Device) bool { return d.IsInput }},
		"output": {schema.DeviceListRequest{IsOutput: types.Ptr(true)}, func(d gomedia.Device) bool { return d.IsOutput }},
		"none":   {schema.DeviceListRequest{Format: types.Ptr("abacus")}, func(gomedia.Device) bool { return false }},
	}
	if len(all.Body) > 0 {
		first := all.Body[0]
		tests["name"] = filter{schema.DeviceListRequest{Name: &first.Name}, func(d gomedia.Device) bool { return d.Name == first.Name }}
		tests["format"] = filter{schema.DeviceListRequest{Format: &first.Format}, func(d gomedia.Device) bool { return d.Format == first.Format }}
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			want := slices.DeleteFunc(slices.Clone(all.Body), func(d gomedia.Device) bool { return !test.match(d) })
			list, err := manager.ListDevices(t.Context(), test.req)
			require.NoError(t, err)
			assert.EqualValues(t, len(want), list.Count)
			assert.Equal(t, want, list.Body)
		})
	}
}

func Test_Device_002(t *testing.T) {
	// Lists at the same time each have every device, once, though they're of
	// different managers
	managers := []*profile.Manager{test.NewProfileManager(t), test.NewProfileManager(t)}
	want, err := managers[0].ListDevices(t.Context(), schema.DeviceListRequest{})
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			list, err := managers[i%2].ListDevices(t.Context(), schema.DeviceListRequest{})
			assert.NoError(t, err)
			assert.Equal(t, want.Body, list.Body)
		})
	}
	wg.Wait()
}
