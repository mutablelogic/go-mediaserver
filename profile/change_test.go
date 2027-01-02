package profile_test

import (
	"encoding/json"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	profile "github.com/mutablelogic/go-mediaserver/profile"
	broadcaster "github.com/mutablelogic/go-server/broadcaster"
	changes "github.com/mutablelogic/go-server/broadcaster/schema"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Change_001(t *testing.T) {
	_, err := profile.New(profile.WithBroadcaster(nil))
	assert.ErrorIs(t, err, gomedia.ErrBadParameter)
}

func Test_Change_002(t *testing.T) {
	// The changes of the devices are published, as they're plugged in and removed
	camera := gomedia.Device{Format: "abacus", Name: "Camera", IsInput: true, IsDefault: true, MediaTypes: []string{"video"}}
	screen := gomedia.Device{Format: "abacus", Name: "Screen", Index: 1, IsInput: true, MediaTypes: []string{"video"}}
	first := gomedia.Device{Format: "abacus", Name: "Screen", IsInput: true, IsDefault: true, MediaTypes: []string{"video"}}
	microphone := gomedia.Device{Format: "abacus", Name: "Camera", IsInput: true, MediaTypes: []string{"audio"}}
	twin := gomedia.Device{Format: "abacus", Name: "Camera", Index: 1, IsInput: true, MediaTypes: []string{"video"}}

	type change struct {
		action changes.ChangeAction
		device gomedia.Device
	}
	for _, test := range []struct {
		name          string
		before, after []gomedia.Device
		want          []change
	}{
		{"none", []gomedia.Device{camera, screen}, []gomedia.Device{camera, screen}, nil},
		{"order", []gomedia.Device{camera, screen}, []gomedia.Device{screen, camera}, nil},
		{"plugged in", nil, []gomedia.Device{camera}, []change{{changes.ChangeCreate, camera}}},
		{"removed", []gomedia.Device{camera}, nil, []change{{changes.ChangeDelete, camera}}},
		{"removed before another", []gomedia.Device{camera, screen}, []gomedia.Device{first}, []change{
			{changes.ChangeDelete, camera}, {changes.ChangeUpdate, first},
		}},
		{"same name", []gomedia.Device{camera}, []gomedia.Device{camera, microphone}, []change{{changes.ChangeCreate, microphone}}},
		{"two the same", []gomedia.Device{camera}, []gomedia.Device{camera, twin}, []change{{changes.ChangeCreate, twin}}},
		{"one of two the same", []gomedia.Device{camera, twin}, []gomedia.Device{camera}, []change{{changes.ChangeDelete, twin}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var mu sync.Mutex
				devices := test.before
				b := broadcaster.New()
				manager, err := profile.New(profile.WithBroadcaster(b), profile.WithDevices(func() []gomedia.Device {
					mu.Lock()
					defer mu.Unlock()
					return devices
				}, time.Second))
				require.NoError(t, err)
				ch := make(chan changes.Change, 10)
				_, err = b.Watch(t.Context(), changes.ChangeFilter{Schema: "profile", Table: "device"}, ch)
				require.NoError(t, err)
				go manager.Run(t.Context(), nil)

				// What's there when it starts isn't a change
				synctest.Wait()
				time.Sleep(1500 * time.Millisecond)
				synctest.Wait()
				assert.Empty(t, ch)

				// Each change is published once
				mu.Lock()
				devices = test.after
				mu.Unlock()
				time.Sleep(3 * time.Second)
				synctest.Wait()
				if assert.Len(t, ch, len(test.want)) {
					for _, want := range test.want {
						got := <-ch
						assert.Equal(t, want.action, got.Action)
						assert.Equal(t, want.device.Name, got.Row)
						var device gomedia.Device
						require.NoError(t, json.Unmarshal(got.Data, &device))
						assert.Equal(t, want.device, device)
					}
				}
			})
		})
	}
}
