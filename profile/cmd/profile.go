package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	// Packages
	httpclient "github.com/mutablelogic/go-mediaserver/profile/httpclient"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	server "github.com/mutablelogic/go-server"
	tui "github.com/mutablelogic/go-server/pkg/tui"
	types "github.com/mutablelogic/go-server/pkg/types"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

type ProfileCommands struct {
	ProfileList   ProfileListCommand   `cmd:"" name:"profiles" help:"List the saved profiles." group:"PROFILES"`
	ProfileGet    ProfileGetCommand    `cmd:"" name:"profile" help:"Get a saved profile, as JSON." group:"PROFILES"`
	ProfileCreate ProfileCreateCommand `cmd:"" name:"profile-create" help:"Save a new profile." group:"PROFILES"`
	ProfileUpdate ProfileUpdateCommand `cmd:"" name:"profile-update" help:"Replace the settings of a saved profile." group:"PROFILES"`
	ProfileDelete ProfileDeleteCommand `cmd:"" name:"profile-delete" help:"Delete a saved profile." group:"PROFILES"`
}

type ProfileListCommand struct {
	schema.ProfileListRequest
}

type ProfileGetCommand struct {
	Name string `arg:"" name:"name" help:"Profile name, such as web-720p."`
}

type ProfileCreateCommand struct {
	Name string `arg:"" name:"name" help:"Profile name, such as web-720p."`
	File string `arg:"" name:"file" help:"JSON file of the settings, or - for the standard input."`
}

type ProfileUpdateCommand struct {
	Name string `arg:"" name:"name" help:"Profile name, such as web-720p."`
	File string `arg:"" name:"file" help:"JSON file of the settings, or - for the standard input. With a serial, such as from the profile command, it's an error if the profile was updated since."`
}

type ProfileDeleteCommand struct {
	Name string `arg:"" name:"name" help:"Profile name, such as web-720p."`
}

// profileRow is a saved profile, as a row of a table
type profileRow struct {
	schema.Profile
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run lists the saved profiles as a table with a summary, or as JSON when debugging
func (cmd *ProfileListCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "ProfileListCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListProfiles(child, cmd.ProfileListRequest)
		if err != nil {
			return err
		}
		if ctx.IsDebug() {
			_, err := fmt.Println(types.Stringify(list))
			return err
		}
		rows := make([]profileRow, 0, len(list.Body))
		for _, profile := range list.Body {
			rows = append(rows, profileRow{profile})
		}
		if _, err := tui.TableFor[profileRow](tui.SetWidth(ctx.IsTerm())).Write(os.Stdout, rows...); err != nil {
			return err
		}
		_, err = tui.TableSummary("profiles", uint(list.Count), uint(len(rows)), list.Offset, list.Limit).Write(os.Stdout)
		return err
	})
}

// Run prints the profile as JSON
func (cmd *ProfileGetCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "ProfileGetCommand", func(child context.Context, client *httpclient.Client) error {
		profile, err := client.GetProfile(child, cmd.Name)
		if err != nil {
			return err
		}
		_, err = fmt.Println(types.Stringify(profile))
		return err
	})
}

// Run saves the profile, and prints it as JSON
func (cmd *ProfileCreateCommand) Run(ctx server.Cmd) error {
	settings, err := readProfile(cmd.File)
	if err != nil {
		return err
	}
	return withClient(ctx, "ProfileCreateCommand", func(child context.Context, client *httpclient.Client) error {
		profile, err := client.CreateProfile(child, cmd.Name, settings.ProfileMeta)
		if err != nil {
			return err
		}
		_, err = fmt.Println(types.Stringify(profile))
		return err
	})
}

// Run replaces the settings of the profile, and prints it as JSON
func (cmd *ProfileUpdateCommand) Run(ctx server.Cmd) error {
	settings, err := readProfile(cmd.File)
	if err != nil {
		return err
	}
	return withClient(ctx, "ProfileUpdateCommand", func(child context.Context, client *httpclient.Client) error {
		// Without a serial, whichever settings it has are replaced
		if settings.Serial == 0 {
			current, err := client.GetProfile(child, cmd.Name)
			if err != nil {
				return err
			}
			settings.Serial = current.Serial
		}
		profile, err := client.UpdateProfile(child, cmd.Name, settings.Serial, settings.ProfileMeta)
		if err != nil {
			return err
		}
		_, err = fmt.Println(types.Stringify(profile))
		return err
	})
}

// Run deletes the profile
func (cmd *ProfileDeleteCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "ProfileDeleteCommand", func(child context.Context, client *httpclient.Client) error {
		profile, err := client.GetProfile(child, cmd.Name)
		if err != nil {
			return err
		}
		profile, err = client.DeleteProfile(child, cmd.Name, profile.Serial)
		if err != nil {
			return err
		} else if ctx.IsDebug() {
			_, err = fmt.Println(types.Stringify(profile))
		} else {
			_, err = fmt.Println("Deleted profile", profile.Name)
		}
		return err
	})
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// readProfile reads a profile from a JSON file, or from the standard input if it's "-".
// A field which a profile doesn't have is an error.
func readProfile(path string) (*schema.Profile, error) {
	r := io.Reader(os.Stdin)
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	var profile schema.Profile
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&profile); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &profile, nil
}

///////////////////////////////////////////////////////////////////////////////
// TABLE

func (profileRow) Header() []string {
	return []string{"Name", "Format", "Video", "Audio", "Subtitle", "Modified", "Description"}
}

func (profileRow) Width(int) int {
	return 0
}

func (r profileRow) Cell(col int) tui.CellText {
	switch col {
	case 0:
		return r.Name
	case 1:
		return r.Output.Format
	case 2:
		if r.Video != nil {
			return r.Video.Name
		}
	case 3:
		if r.Audio != nil {
			return r.Audio.Name
		}
	case 4:
		if r.Subtitle != nil {
			return r.Subtitle.Name
		}
	case 5:
		if r.ModifiedAt != nil {
			return r.ModifiedAt.Local().Format(time.DateTime)
		}
		return r.CreatedAt.Local().Format(time.DateTime)
	case 6:
		return r.Description
	}
	return ""
}
