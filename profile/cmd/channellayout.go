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

type ChannelLayoutCommands struct {
	ChannelLayoutList ChannelLayoutListCommand `cmd:"" name:"channel-layouts" help:"List the channel layouts." group:"CAPABILITIES"`
	ChannelLayoutGet  ChannelLayoutGetCommand  `cmd:"" name:"channel-layout" help:"Get a channel layout." group:"CAPABILITIES"`
}

type ChannelLayoutListCommand struct {
	schema.ChannelLayoutListRequest
}

type ChannelLayoutGetCommand struct {
	Name string `arg:"" name:"name" help:"Channel layout name, such as 5.1."`
}

// channelLayoutRow is a channel layout, as a row of a table
type channelLayoutRow struct {
	gomedia.ChannelLayout
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run lists the channel layouts as a table with a summary, or as JSON when
// debugging
func (cmd *ChannelLayoutListCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "ChannelLayoutListCommand", func(child context.Context, client *httpclient.Client) error {
		list, err := client.ListChannelLayouts(child, cmd.ChannelLayoutListRequest)
		if err != nil {
			return err
		}
		if ctx.IsDebug() {
			_, err := fmt.Println(types.Stringify(list))
			return err
		}
		rows := make([]channelLayoutRow, 0, len(list.Body))
		for _, layout := range list.Body {
			rows = append(rows, channelLayoutRow{layout})
		}
		if _, err := tui.TableFor[channelLayoutRow](tui.SetWidth(ctx.IsTerm())).Write(os.Stdout, rows...); err != nil {
			return err
		}
		_, err = tui.TableSummary("channel layouts", uint(list.Count), uint(len(rows)), list.Offset, list.Limit).Write(os.Stdout)
		return err
	})
}

// Run prints the channel layout as JSON
func (cmd *ChannelLayoutGetCommand) Run(ctx server.Cmd) error {
	return withClient(ctx, "ChannelLayoutGetCommand", func(child context.Context, client *httpclient.Client) error {
		layout, err := client.GetChannelLayout(child, cmd.Name)
		if err != nil {
			return err
		}
		_, err = fmt.Println(layout)
		return err
	})
}

///////////////////////////////////////////////////////////////////////////////
// TABLE

func (channelLayoutRow) Header() []string {
	return []string{"Name", "Channels"}
}

func (channelLayoutRow) Width(int) int {
	return 0
}

func (r channelLayoutRow) Cell(col int) tui.CellText {
	switch col {
	case 0:
		return r.Name
	case 1:
		return r.NumChannels
	default:
		return ""
	}
}
