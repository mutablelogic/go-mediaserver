package schema

import (
	"encoding/json"
	"math"
	"time"

	// Packages
	profile "github.com/mutablelogic/go-mediaserver/profile/schema"
	sqlite "github.com/mutablelogic/go-sqlite"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// ProfileName selects a profile to get
type ProfileName string

// ProfileSerial selects a profile to update or delete, when its serial is the stored one
type ProfileSerial struct {
	Name   string
	Serial uint64
}

// ProfileInsert is a profile which is created
type ProfileInsert struct {
	Name string
	profile.ProfileMeta
}

// ProfileUpdate is what a profile's description and settings are replaced with
type ProfileUpdate profile.ProfileMeta

// ProfileListRequest selects the profiles which are listed
type ProfileListRequest profile.ProfileListRequest

// Profile is a profile which is read
type Profile profile.Profile

// ProfileList is a page of profiles which are read
type ProfileList profile.ProfileList

///////////////////////////////////////////////////////////////////////////////
// SELECTORS

func (name ProfileName) Select(bind *sqlite.Bind, op sqlite.Op) (string, error) {
	bind.Set("name", string(name))
	switch op {
	case sqlite.Get:
		return bind.Query("profile.get"), nil
	}
	return "", sqlite.ErrNotImplemented.Withf("profile name: %v", op)
}

func (p ProfileSerial) Select(bind *sqlite.Bind, op sqlite.Op) (string, error) {
	// A serial which SQLite can't have is one which no profile has
	serial := int64(-1)
	if p.Serial <= math.MaxInt64 {
		serial = int64(p.Serial)
	}
	bind.Set("name", p.Name)
	bind.Set("serial", serial)
	switch op {
	case sqlite.Update:
		return bind.Query("profile.update"), nil
	case sqlite.Delete:
		return bind.Query("profile.delete"), nil
	}
	return "", sqlite.ErrNotImplemented.Withf("profile serial: %v", op)
}

func (req ProfileListRequest) Select(bind *sqlite.Bind, op sqlite.Op) (string, error) {
	switch op {
	case sqlite.List:
		limit := sqlite.OffsetLimit{Offset: min(req.Offset, math.MaxInt64), Limit: req.Limit}
		limit.Bind(bind, ListLimit)
		return bind.Query("profile.list"), nil
	}
	return "", sqlite.ErrNotImplemented.Withf("profiles: %v", op)
}

///////////////////////////////////////////////////////////////////////////////
// WRITERS

func (p ProfileInsert) Insert(bind *sqlite.Bind) (string, error) {
	bind.Set("name", p.Name)
	if err := bindMeta(bind, p.ProfileMeta); err != nil {
		return "", err
	}
	return bind.Query("profile.create"), nil
}

func (ProfileInsert) Update(*sqlite.Bind) error {
	return sqlite.ErrNotImplemented.With("a profile is updated with ProfileUpdate")
}

func (ProfileUpdate) Insert(*sqlite.Bind) (string, error) {
	return "", sqlite.ErrNotImplemented.With("a profile is created with ProfileInsert")
}

func (p ProfileUpdate) Update(bind *sqlite.Bind) error {
	return bindMeta(bind, profile.ProfileMeta(p))
}

///////////////////////////////////////////////////////////////////////////////
// READERS

func (p *Profile) Scan(row sqlite.Row) error {
	var meta string
	var modified time.Time
	if err := row.Scan(&p.Name, &p.Serial, &meta, &p.CreatedAt, &modified); err != nil {
		return err
	}
	p.ModifiedAt = nil
	if !modified.IsZero() {
		p.ModifiedAt = &modified
	}
	return json.Unmarshal([]byte(meta), &p.ProfileMeta)
}

func (list *ProfileList) Scan(row sqlite.Row) error {
	var p Profile
	if err := p.Scan(row); err != nil {
		return err
	}
	list.Body = append(list.Body, profile.Profile(p))
	return nil
}

func (list *ProfileList) ScanCount(row sqlite.Row) error {
	return row.Scan(&list.Count)
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE FUNCTIONS

// bindMeta binds a profile's description and settings, as JSON, and the time
func bindMeta(bind *sqlite.Bind, meta profile.ProfileMeta) error {
	data, err := json.Marshal(meta)
	if err != nil {
		return sqlite.ErrBadParameter.Withf("profile: %w", err)
	}
	bind.Set("meta", string(data))
	bind.Set("now", time.Now().UTC())
	return nil
}
