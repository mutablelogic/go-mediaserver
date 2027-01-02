package profile_test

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

func Test_Format_001(t *testing.T) {
	// A name is of a format which can be read, one of whose names it is, and of
	// one which can be written, with its codecs
	manager := test.NewProfileManager(t)
	list, err := manager.ListFormats(t.Context(), schema.FormatListRequest{Name: types.Ptr("mp4")})
	require.NoError(t, err)
	assert.EqualValues(t, 2, list.Count)
	require.Len(t, list.Body, 2)
	input, output := list.Body[0], list.Body[1]
	assert.True(t, input.IsInput)
	assert.Contains(t, input.Name, ",mp4,")
	assert.NotEmpty(t, input.Opts)
	assert.True(t, output.IsOutput)
	assert.Equal(t, "mp4", output.Name)
	assert.NotEmpty(t, output.Opts)
	assert.Contains(t, output.Audio, "aac")

	// Its whole name is of it too
	list, err = manager.ListFormats(t.Context(), schema.FormatListRequest{Name: types.Ptr(input.Name)})
	require.NoError(t, err)
	assert.Equal(t, []gomedia.Format{input}, list.Body)

	// There's none with part of a name, or none at all
	for _, name := range []string{"mp", "abacus", ""} {
		list, err = manager.ListFormats(t.Context(), schema.FormatListRequest{Name: &name})
		require.NoError(t, err)
		assert.Zero(t, list.Count, name)
		assert.NotNil(t, list.Body, name)
	}
}

func Test_Format_002(t *testing.T) {
	// Each filter has only those which match, without codecs or options
	manager := test.NewProfileManager(t)
	all, err := manager.ListFormats(t.Context(), schema.FormatListRequest{})
	require.NoError(t, err)
	assert.Len(t, all.Body, int(all.Count))

	for name, test := range map[string]struct {
		req   schema.FormatListRequest
		match func(gomedia.Format) bool
	}{
		"all":       {schema.FormatListRequest{}, func(gomedia.Format) bool { return true }},
		"input":     {schema.FormatListRequest{IsInput: types.Ptr(true)}, func(f gomedia.Format) bool { return f.IsInput }},
		"not input": {schema.FormatListRequest{IsInput: types.Ptr(false)}, func(f gomedia.Format) bool { return !f.IsInput }},
		"output":    {schema.FormatListRequest{IsOutput: types.Ptr(true)}, func(f gomedia.Format) bool { return f.IsOutput }},
	} {
		t.Run(name, func(t *testing.T) {
			want := slices.DeleteFunc(slices.Clone(all.Body), func(f gomedia.Format) bool { return !test.match(f) })
			list, err := manager.ListFormats(t.Context(), test.req)
			require.NoError(t, err)
			assert.NotEmpty(t, list.Body)
			assert.Equal(t, want, list.Body)
			for _, format := range list.Body {
				assert.Empty(t, format.Opts, format.Name)
				assert.Empty(t, slices.Concat(format.Audio, format.Video, format.Subtitle), format.Name)
			}
		})
	}
}

func Test_Format_003(t *testing.T) {
	// An extension is any of a format's, with or without its dot, in any case
	manager := test.NewProfileManager(t)
	var want []gomedia.Format
	for _, ext := range []string{"mkv", ".mkv", "MKV"} {
		list, err := manager.ListFormats(t.Context(), schema.FormatListRequest{Ext: &ext})
		require.NoError(t, err)
		assert.Equal(t, ext, *list.Ext, "the request is changed")
		assert.GreaterOrEqual(t, len(list.Body), 2, ext)
		for _, format := range list.Body {
			assert.Contains(t, format.Ext, "mkv", format.Name)
		}
		if want == nil {
			want = list.Body
		}
		assert.Equal(t, want, list.Body, ext)
	}

	// None doesn't match those without extensions
	list, err := manager.ListFormats(t.Context(), schema.FormatListRequest{Ext: types.Ptr(".")})
	require.NoError(t, err)
	assert.Empty(t, list.Body)
}
