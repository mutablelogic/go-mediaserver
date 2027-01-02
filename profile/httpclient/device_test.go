package httpclient_test

import (
	"slices"
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Device_001(t *testing.T) {
	// The filters reach the server. There may be no devices, such as in CI.
	client := test.NewProfileClient(t)
	all, err := client.ListDevices(t.Context(), schema.DeviceListRequest{})
	require.NoError(t, err)
	assert.Len(t, all.Body, int(all.Count))

	req := schema.DeviceListRequest{Type: types.Ptr(gomedia.Audio), IsInput: types.Ptr(true), IsOutput: types.Ptr(false)}
	list, err := client.ListDevices(t.Context(), req)
	require.NoError(t, err)
	assert.Equal(t, req, list.DeviceListRequest)
	for _, device := range list.Body {
		assert.True(t, device.IsInput, device.Name)
		assert.True(t, slices.Contains(device.MediaTypes, "audio"), device.Name)
	}

	for _, req := range []schema.DeviceListRequest{{Name: types.Ptr("abacus")}, {Format: types.Ptr("abacus")}} {
		list, err := client.ListDevices(t.Context(), req)
		require.NoError(t, err)
		assert.Empty(t, list.Body)
	}
}
