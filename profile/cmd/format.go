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
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	tui "github.com/mutablelogic/go-server/pkg/tui"
	types "github.com/mutablelogic/go-server/pkg/types"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

type FormatCommands struct {
	FormatList FormatListCommand `cmd:"" name:"formats" help:"List the file formats." group:"CAPABILITIES"`
	FormatGet  FormatGetCommand  `cmd:"" name:"format" help:"Get the file formats of a name, with their codecs and options." group:"CAPABILITIES"`
}

type FormatListCommand struct {
	schema.FormatListRequest
}

type FormatGetCommand struct {
	Name string `arg:"" name:"name" help:"Format name, such as mp4."`
}

// formatRow is a file format, as a row of a table
type formatRow struct {
	gomedia.Format
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run lists the file formats as a table with a summary, or as JSON when debugging
func (cmd *FormatListCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "FormatListCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListFormats(child, cmd.FormatListRequest)
		if err != nil {
			return err
		}
		if ctx.IsDebug() {
			_, err := fmt.Println(types.Stringify(list))
			return err
		}
		rows := make([]formatRow, 0, len(list.Body))
		for _, format := range list.Body {
			rows = append(rows, formatRow{format})
		}
		if _, err := tui.TableFor[formatRow](tui.SetWidth(ctx.IsTerm())).Write(os.Stdout, rows...); err != nil {
			return err
		}
		_, err = tui.TableSummary("formats", uint(list.Count), uint(len(rows)), list.Offset, list.Limit).Write(os.Stdout)
		return err
	})
}

// Run prints the formats of the name as JSON
func (cmd *FormatGetCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "FormatGetCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListFormats(child, schema.FormatListRequest{Name: types.Ptr(cmd.Name)})
		if err != nil {
			return err
		} else if len(list.Body) == 0 {
			return httpresponse.ErrNotFound.Withf("format %q", cmd.Name)
		}
		_, err = fmt.Println(types.Stringify(list.Body))
		return err
	})
}

///////////////////////////////////////////////////////////////////////////////
// TABLE

func (formatRow) Header() []string {
	return []string{"Name", "Input", "Output", "Extensions", "Description"}
}

func (formatRow) Width(int) int {
	return 0
}

func (r formatRow) Cell(col int) tui.CellText {
	switch col {
	case 0:
		return r.Name
	case 1:
		return yes(r.IsInput)
	case 2:
		return yes(r.IsOutput)
	case 3:
		return strings.ReplaceAll(r.Ext, ",", ", ")
	case 4:
		return r.Description
	default:
		return ""
	}
}
