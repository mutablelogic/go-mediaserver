package sqlite_test

import (
	"path/filepath"
	"sync"
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	profile "github.com/mutablelogic/go-mediaserver/profile/schema"
	store "github.com/mutablelogic/go-mediaserver/profile/store"
	sqlite "github.com/mutablelogic/go-mediaserver/profile/store/sqlite"
	schema "github.com/mutablelogic/go-mediaserver/profile/store/sqlite/schema"
	test "github.com/mutablelogic/go-mediaserver/profile/store/test"
	changes "github.com/mutablelogic/go-server/broadcaster/schema"
	gosqlite "github.com/mutablelogic/go-sqlite"
	ncruces "github.com/mutablelogic/go-sqlite/ncruces"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

// open returns a store which is closed once the test ends
func open(t *testing.T, path string) *sqlite.Store {
	t.Helper()
	s, err := sqlite.New(t.Context(), path)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, s.Close()) })
	return s
}

func Test_Store_Memory(t *testing.T) {
	test.Store(t, func(t *testing.T) store.Store { return open(t, sqlite.Memory) })
}

func Test_Store_File(t *testing.T) {
	test.Store(t, func(t *testing.T) store.Store { return open(t, filepath.Join(t.TempDir(), "profile.db")) })
}

func Test_Store_Reopen(t *testing.T) {
	// What's stored in a file is there when it's opened again
	path := filepath.Join(t.TempDir(), "profile.db")
	s, err := sqlite.New(t.Context(), path)
	require.NoError(t, err)
	created, err := s.Create(t.Context(), "a", test.Meta(t, "one"))
	require.NoError(t, err)
	require.NoError(t, s.Close())

	got, err := open(t, path).Get(t.Context(), "a")
	require.NoError(t, err)
	assert.Equal(t, created, got)
}

func Test_Store_Open(t *testing.T) {
	_, err := sqlite.New(t.Context(), "")
	assert.ErrorIs(t, err, gomedia.ErrBadParameter)

	// A database which is from a later version isn't opened
	path := filepath.Join(t.TempDir(), "profile.db")
	db, err := ncruces.Open(t.Context(), path)
	require.NoError(t, err)
	require.NoError(t, gosqlite.SetVersion(t.Context(), db, schema.Version+1))
	require.NoError(t, db.Close())
	_, err = sqlite.New(t.Context(), path)
	assert.ErrorIs(t, err, gomedia.ErrNotImplemented)
}

// publisher keeps the changes which are published
type publisher struct {
	sync.Mutex
	changes []changes.Change
}

func (p *publisher) Publish(change changes.Change) int {
	p.Lock()
	defer p.Unlock()
	p.changes = append(p.changes, change)
	return 1
}

// take returns the actions which were published since it was last called
func (p *publisher) take(t *testing.T) []changes.ChangeAction {
	p.Lock()
	defer p.Unlock()
	var result []changes.ChangeAction
	for _, change := range p.changes {
		assert.Equal(t, profile.SchemaName, change.Schema)
		assert.Equal(t, profile.ProfileTable, change.Table)
		result = append(result, change.Action)
	}
	p.changes = nil
	return result
}

func Test_Store_Broadcaster(t *testing.T) {
	_, err := sqlite.New(t.Context(), sqlite.Memory, sqlite.WithBroadcaster(nil))
	assert.ErrorIs(t, err, gomedia.ErrBadParameter)

	for name, path := range map[string]string{"memory": sqlite.Memory, "file": filepath.Join(t.TempDir(), "profile.db")} {
		t.Run(name, func(t *testing.T) {
			p := new(publisher)
			s, err := sqlite.New(t.Context(), path, sqlite.WithBroadcaster(p))
			require.NoError(t, err)
			defer s.Close()
			assert.Empty(t, p.take(t))

			_, err = s.Create(t.Context(), "a", test.Meta(t, "one"))
			require.NoError(t, err)
			assert.Equal(t, []changes.ChangeAction{changes.ChangeCreate}, p.take(t))
			_, err = s.Update(t.Context(), "a", 1, test.Meta(t, "two"))
			require.NoError(t, err)
			assert.Equal(t, []changes.ChangeAction{changes.ChangeUpdate}, p.take(t))

			// What isn't changed isn't published
			_, err = s.Create(t.Context(), "a", test.Meta(t, "three"))
			assert.Error(t, err)
			_, err = s.Update(t.Context(), "a", 1, test.Meta(t, "three"))
			assert.Error(t, err)
			_, err = s.Delete(t.Context(), "a", 1)
			assert.Error(t, err)
			assert.Empty(t, p.take(t))

			_, err = s.Delete(t.Context(), "a", 2)
			require.NoError(t, err)
			assert.Equal(t, []changes.ChangeAction{changes.ChangeDelete}, p.take(t))
		})
	}
}
