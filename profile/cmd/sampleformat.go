package cmd

import (
	"context"
	"fmt"
	"os"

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

type SampleFormatCommands struct {
	SampleFormatList SampleFormatListCommand `cmd:"" name:"sample-formats" help:"List the sample formats." group:"CAPABILITIES"`
	SampleFormatGet  SampleFormatGetCommand  `cmd:"" name:"sample-format" help:"Get a sample format." group:"CAPABILITIES"`
}

type SampleFormatListCommand struct {
	schema.SampleFormatListRequest
}

type SampleFormatGetCommand struct {
	Name string `arg:"" name:"name" help:"Sample format name, such as fltp."`
}

// sampleFormatRow is a sample format, as a row of a table
type sampleFormatRow struct {
	gomedia.SampleFormat
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run lists the sample formats as a table with a summary, or as JSON when
// debugging
func (cmd *SampleFormatListCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "SampleFormatListCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListSampleFormats(child, cmd.SampleFormatListRequest)
		if err != nil {
			return err
		}
		if ctx.IsDebug() {
			_, err := fmt.Println(types.Stringify(list))
			return err
		}
		rows := make([]sampleFormatRow, 0, len(list.Body))
		for _, format := range list.Body {
			rows = append(rows, sampleFormatRow{format})
		}
		if _, err := tui.TableFor[sampleFormatRow](tui.SetWidth(ctx.IsTerm())).Write(os.Stdout, rows...); err != nil {
			return err
		}
		_, err = tui.TableSummary("sample formats", uint(list.Count), uint(len(rows)), list.Offset, list.Limit).Write(os.Stdout)
		return err
	})
}

// Run prints the sample format as JSON
func (cmd *SampleFormatGetCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "SampleFormatGetCommand", func(child context.Context, client *httpclient.Client) error {
		format, err := client.GetSampleFormat(child, cmd.Name)
		if err != nil {
			return err
		}
		_, err = fmt.Println(format)
		return err
	})
}

///////////////////////////////////////////////////////////////////////////////
// TABLE

func (sampleFormatRow) Header() []string {
	return []string{"Name", "Bytes per Sample", "Planar"}
}

func (sampleFormatRow) Width(int) int {
	return 0
}

func (r sampleFormatRow) Cell(col int) tui.CellText {
	switch col {
	case 0:
		return r.Name
	case 1:
		return r.ByteDepth
	case 2:
		if r.IsPlanar {
			return "yes"
		}
		return "no"
	default:
		return ""
	}
}
