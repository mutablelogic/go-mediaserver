package httpclient_test

import (
	"os/exec"
	"strings"
	"testing"

	// Packages
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Client_001(t *testing.T) {
	// A program which uses the client doesn't need FFmpeg to build
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	require.NoError(t, err, string(out))
	for _, pkg := range strings.Fields(string(out)) {
		assert.NotContains(t, pkg, "go-media/sys/")
	}
}
