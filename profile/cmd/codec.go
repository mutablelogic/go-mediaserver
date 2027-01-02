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

type CodecCommands struct {
	CodecList CodecListCommand `cmd:"" name:"codecs" help:"List the encoders and decoders." group:"CAPABILITIES"`
	CodecGet  CodecGetCommand  `cmd:"" name:"codec" help:"Get the encoder and decoder of a name, with their options." group:"CAPABILITIES"`
}

type CodecListCommand struct {
	schema.CodecListRequest
}

type CodecGetCommand struct {
	Name string `arg:"" name:"name" help:"Codec name, such as aac."`
}

// codecRow is a codec, as a row of a table
type codecRow struct {
	gomedia.Codec
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run lists the codecs as a table with a summary, or as JSON when debugging
func (cmd *CodecListCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "CodecListCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListCodecs(child, cmd.CodecListRequest)
		if err != nil {
			return err
		}
		if ctx.IsDebug() {
			_, err := fmt.Println(types.Stringify(list))
			return err
		}
		rows := make([]codecRow, 0, len(list.Body))
		for _, codec := range list.Body {
			rows = append(rows, codecRow{codec})
		}
		if _, err := tui.TableFor[codecRow](tui.SetWidth(ctx.IsTerm())).Write(os.Stdout, rows...); err != nil {
			return err
		}
		_, err = tui.TableSummary("codecs", uint(list.Count), uint(len(rows)), list.Offset, list.Limit).Write(os.Stdout)
		return err
	})
}

// Run prints the codecs of the name as JSON
func (cmd *CodecGetCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "CodecGetCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListCodecs(child, schema.CodecListRequest{Name: types.Ptr(cmd.Name)})
		if err != nil {
			return err
		} else if len(list.Body) == 0 {
			return httpresponse.ErrNotFound.Withf("codec %q", cmd.Name)
		}
		_, err = fmt.Println(types.Stringify(list.Body))
		return err
	})
}

///////////////////////////////////////////////////////////////////////////////
// TABLE

func (codecRow) Header() []string {
	return []string{"Name", "Type", "Encoder", "Decoder", "Hardware", "Description"}
}

func (codecRow) Width(int) int {
	return 0
}

func (r codecRow) Cell(col int) tui.CellText {
	switch col {
	case 0:
		return r.Name
	case 1:
		return r.Type.String()
	case 2:
		return yes(r.IsEncoder)
	case 3:
		return yes(r.IsDecoder)
	case 4:
		return strings.Join(r.Hardware, ", ")
	case 5:
		return r.Description
	default:
		return ""
	}
}

// yes returns "yes" if it's set, or nothing
func yes(value bool) string {
	if value {
		return "yes"
	}
	return ""
}
