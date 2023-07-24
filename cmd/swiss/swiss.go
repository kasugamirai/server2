package main

import (
	"fmt"
	"github.com/alecthomas/kong"
	"os"
)

type (
	Global struct {
		Debug bool `help:"Enable debug mode."`
	}
	DevCmd struct {
		Arg string `help:"arg to dev cmd"`
	}
	HelpCmd struct {
		//Arg string `help:"arg to dev cmd"`
	}
)

func (c *DevCmd) Run(g *Global) error {
	fmt.Println("dev")
	return nil
}

var cli struct {
	Global
	Help HelpCmd `cmd:"" help:"show help info" default:"1"`
	Dev  DevCmd  `cmd:"" help:"dev sub command"`
}

func main() {
	parser, err := kong.New(&cli,
		kong.ShortUsageOnError(),
		kong.Name("swiss"),
		kong.Description("a nostr utility project"),
	)
	if err != nil {
		return
	}
	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	if ctx.Command() == "help" {
		_ = ctx.PrintUsage(false)
	} else {
		err = ctx.Run(&cli.Global)
		if err != nil {
			fmt.Println(err.Error())
		}
	}
}
