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

	// The tags and each operation are documented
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
	if assert.Len(t, spec.Tags, 2) {
		assert.Equal(t, "Profile", spec.Tags[0].Name)
		assert.Equal(t, "Capabilities", spec.Tags[1].Name)
		assert.NotEmpty(t, spec.Tags[0].Description)
		assert.NotEmpty(t, spec.Tags[1].Description)
	}
	assert.Len(t, spec.Paths, 12)
	var count int
	for path, item := range spec.Paths {
		assert.Contains(t, item, "get", path)
		for _, method := range []string{"get", "post", "put", "delete"} {
			if _, ok := item[method]; !ok {
				continue
			}
			var op struct {
				Summary, Description string
			}
			require.NoError(t, json.Unmarshal(item[method], &op))
			assert.NotEmpty(t, op.Summary, "%s %s", method, path)
			assert.NotEmpty(t, op.Description, "%s %s", method, path)
			count++
		}
	}
	assert.Equal(t, 15, count)
}
