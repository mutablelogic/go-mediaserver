package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	httpclient "github.com/mutablelogic/go-mediaserver/profile/httpclient"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	server "github.com/mutablelogic/go-server"
	tui "github.com/mutablelogic/go-server/pkg/tui"
	types "github.com/mutablelogic/go-server/pkg/types"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

type DeviceCommands struct {
	DeviceList DeviceListCommand `cmd:"" name:"devices" help:"List the server's cameras, microphones and other devices." group:"CAPABILITIES"`
}

type DeviceListCommand struct {
	schema.DeviceListRequest
}

// deviceRow is a device, as a row of a table
type deviceRow struct {
	gomedia.Device
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run lists the devices as a table with a summary, or as JSON when debugging
func (cmd *DeviceListCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "DeviceListCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListDevices(child, cmd.DeviceListRequest)
		if err != nil {
			return err
		}
		if ctx.IsDebug() {
			_, err := fmt.Println(types.Stringify(list))
			return err
		}
		rows := make([]deviceRow, 0, len(list.Body))
		for _, device := range list.Body {
			rows = append(rows, deviceRow{device})
		}
		if _, err := tui.TableFor[deviceRow](tui.SetWidth(ctx.IsTerm())).Write(os.Stdout, rows...); err != nil {
			return err
		}
		_, err = tui.TableSummary("devices", uint(list.Count), uint(len(rows)), list.Offset, list.Limit).Write(os.Stdout)
		return err
	})
}

///////////////////////////////////////////////////////////////////////////////
// TABLE

func (deviceRow) Header() []string {
	return []string{"Name", "Format", "Index", "Type", "Input", "Output", "Default", "Description"}
}

func (deviceRow) Width(int) int {
	return 0
}

func (r deviceRow) Cell(col int) tui.CellText {
	switch col {
	case 0:
		return r.Name
	case 1:
		return r.Format
	case 2:
		return r.Index
	case 3:
		return strings.Join(r.MediaTypes, ", ")
	case 4:
		return yes(r.IsInput)
	case 5:
		return yes(r.IsOutput)
	case 6:
		return yes(r.IsDefault)
	case 7:
		// It's often the name
		if r.Description != r.Name {
			return r.Description
		}
		return ""
	default:
		return ""
	}
}
