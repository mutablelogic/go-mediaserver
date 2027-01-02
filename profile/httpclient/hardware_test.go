package httpclient_test

import (
	"testing"

	// Packages
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Hardware_001(t *testing.T) {
	// The filters reach the server. There may be no hardware, such as in CI.
	client := test.NewProfileClient(t)
	all, err := client.ListHardware(t.Context(), schema.HardwareListRequest{})
	require.NoError(t, err)
	assert.Len(t, all.Body, int(all.Count))

	req := schema.HardwareListRequest{IsDefault: types.Ptr(true)}
	list, err := client.ListHardware(t.Context(), req)
	require.NoError(t, err)
	assert.Equal(t, req, list.HardwareListRequest)
	assert.LessOrEqual(t, len(list.Body), 1)
	for _, h := range list.Body {
		assert.True(t, h.IsDefault, h.Type)
	}

	list, err = client.ListHardware(t.Context(), schema.HardwareListRequest{Type: types.Ptr("abacus")})
	require.NoError(t, err)
	assert.Empty(t, list.Body)
}
