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

type PixelFormatCommands struct {
	PixelFormatList PixelFormatListCommand `cmd:"" name:"pixel-formats" help:"List the pixel formats." group:"CAPABILITIES"`
	PixelFormatGet  PixelFormatGetCommand  `cmd:"" name:"pixel-format" help:"Get a pixel format." group:"CAPABILITIES"`
}

type PixelFormatListCommand struct {
	schema.PixelFormatListRequest
}

type PixelFormatGetCommand struct {
	Name string `arg:"" name:"name" help:"Pixel format name, such as yuv420p."`
}

// pixelFormatRow is a pixel format, as a row of a table
type pixelFormatRow struct {
	gomedia.PixelFormat
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run lists the pixel formats as a table with a summary, or as JSON when
// debugging
func (cmd *PixelFormatListCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "PixelFormatListCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListPixelFormats(child, cmd.PixelFormatListRequest)
		if err != nil {
			return err
		}
		if ctx.IsDebug() {
			_, err := fmt.Println(types.Stringify(list))
			return err
		}
		rows := make([]pixelFormatRow, 0, len(list.Body))
		for _, format := range list.Body {
			rows = append(rows, pixelFormatRow{format})
		}
		if _, err := tui.TableFor[pixelFormatRow](tui.SetWidth(ctx.IsTerm())).Write(os.Stdout, rows...); err != nil {
			return err
		}
		_, err = tui.TableSummary("pixel formats", uint(list.Count), uint(len(rows)), list.Offset, list.Limit).Write(os.Stdout)
		return err
	})
}

// Run prints the pixel format as JSON
func (cmd *PixelFormatGetCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "PixelFormatGetCommand", func(child context.Context, client *httpclient.Client) error {
		format, err := client.GetPixelFormat(child, cmd.Name)
		if err != nil {
			return err
		}
		_, err = fmt.Println(format)
		return err
	})
}

///////////////////////////////////////////////////////////////////////////////
// TABLE

func (pixelFormatRow) Header() []string {
	return []string{"Name", "Planes", "Bits per Pixel", "Properties"}
}

func (pixelFormatRow) Width(int) int {
	return 0
}

func (r pixelFormatRow) Cell(col int) tui.CellText {
	switch col {
	case 0:
		return r.Name
	case 1:
		return r.NumPlanes
	case 2:
		return r.BitDepth
	case 3:
		return r.properties()
	default:
		return ""
	}
}

// properties returns what the pixel format is, such as "planar, alpha"
func (r pixelFormatRow) properties() string {
	var result []string
	for _, property := range []struct {
		name string
		set  bool
	}{
		{"hardware", r.IsHWAccel},
		{"planar", r.IsPlanar},
		{"rgb", r.IsRGB},
		{"alpha", r.HasAlpha},
		{"float", r.IsFloat},
		{"big-endian", r.IsBigEndian},
	} {
		if property.set {
			result = append(result, property.name)
		}
	}
	return strings.Join(result, ", ")
}
