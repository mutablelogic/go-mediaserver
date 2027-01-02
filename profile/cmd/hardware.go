package cmd

import (
	"context"
	"fmt"
	"os"

	// Packages
	httpclient "github.com/mutablelogic/go-mediaserver/profile/httpclient"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	server "github.com/mutablelogic/go-server"
	tui "github.com/mutablelogic/go-server/pkg/tui"
	types "github.com/mutablelogic/go-server/pkg/types"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

type HardwareCommands struct {
	HardwareList HardwareListCommand `cmd:"" name:"hardware" help:"List the server's GPUs, and other hardware for video." group:"CAPABILITIES"`
}

type HardwareListCommand struct {
	schema.HardwareListRequest
}

// hardwareRow is a GPU or other hardware, as a row of a table
type hardwareRow struct {
	schema.Hardware
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run lists the hardware as a table with a summary, or as JSON when debugging
func (cmd *HardwareListCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "HardwareListCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListHardware(child, cmd.HardwareListRequest)
		if err != nil {
			return err
		}
		if ctx.IsDebug() {
			_, err := fmt.Println(types.Stringify(list))
			return err
		}
		rows := make([]hardwareRow, 0, len(list.Body))
		for _, hardware := range list.Body {
			rows = append(rows, hardwareRow{hardware})
		}
		if _, err := tui.TableFor[hardwareRow](tui.SetWidth(ctx.IsTerm())).Write(os.Stdout, rows...); err != nil {
			return err
		}
		_, err = tui.TableSummary("hardware devices", uint(list.Count), uint(len(rows)), list.Offset, list.Limit).Write(os.Stdout)
		return err
	})
}

///////////////////////////////////////////////////////////////////////////////
// TABLE

func (hardwareRow) Header() []string {
	return []string{"Type", "Device", "Default", "Software", "Description"}
}

func (hardwareRow) Width(int) int {
	return 0
}

func (r hardwareRow) Cell(col int) tui.CellText {
	switch col {
	case 0:
		return r.Type
	case 1:
		return r.Device
	case 2:
		return yes(r.IsDefault)
	case 3:
		return yes(r.IsSoftware)
	case 4:
		return r.Description
	default:
		return ""
	}
}
