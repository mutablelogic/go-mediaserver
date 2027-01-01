package profile_test

import (
	"testing"

	// Packages
	test "github.com/mutablelogic/go-mediaserver/test"
	assert "github.com/stretchr/testify/assert"
)

func Test_Manager_001(t *testing.T) {
	assert := assert.New(t)
	profile := test.NewProfileManager(t)
	assert.NotNil(profile)
}
