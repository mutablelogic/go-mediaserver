package httphandler_test

import (
	"encoding/json"
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	httphandler "github.com/mutablelogic/go-mediaserver/profile/httphandler"
	test "github.com/mutablelogic/go-mediaserver/test"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

///////////////////////////////////////////////////////////////////////////////
// TESTS

func Test_Handlers_001(t *testing.T) {
	assert.ErrorIs(t, httphandler.RegisterHandlers(nil, nil), gomedia.ErrBadParameter)

	// The tag and each operation are documented
	_, router := test.NewProfileServer(t)
	data, err := json.Marshal(router.Spec())
	require.NoError(t, err)
	var spec struct {
		Tags []struct {
			Name, Description string
		}
		Paths map[string]map[string]json.RawMessage
	}
	require.NoError(t, json.Unmarshal(data, &spec))
	if assert.Len(t, spec.Tags, 1) {
		assert.Equal(t, "Capabilities", spec.Tags[0].Name)
		assert.NotEmpty(t, spec.Tags[0].Description)
	}
	assert.Len(t, spec.Paths, 2)
	for path, item := range spec.Paths {
		var op struct {
			Summary, Description string
		}
		require.Contains(t, item, "get", path)
		require.NoError(t, json.Unmarshal(item["get"], &op))
		assert.NotEmpty(t, op.Summary, path)
		assert.NotEmpty(t, op.Description, path)
	}
}
