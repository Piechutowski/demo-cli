package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

// packCommand demonstrates a SLICE flag — a flag you can repeat to collect
// many values — plus reading a global flag from a leaf command.
//
// Try:  demo-cli pack -i socks -i towel -i "sense of adventure"
func packCommand() *cli.Command {
	return &cli.Command{
		Name:      "pack",
		Aliases:   []string{"bag"},
		Usage:     "pack a bag (a lesson in repeatable slice flags)",
		ArgsUsage: "[destination]",
		Description: `LESSON: slice flags.

Most flags hold a single value. A SLICE flag can be given MANY times and
collects every value into a list:

    demo-cli pack --item socks --item towel --item snacks Mars
             ^^^^ repeated flag ...........  ........... argument

Use it for "one or more of a thing": files to process, tags to apply,
headers to send. Here, it's what to throw in your bag.`,
		Flags: []cli.Flag{
			&cli.StringSliceFlag{
				Name:    "item",
				Aliases: []string{"i"},
				Usage:   "an item to pack (repeat the flag for more)",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			banner(cmd)

			destination := cmd.Args().First()
			if destination == "" {
				destination = "somewhere nice"
			}

			items := cmd.StringSlice("item")
			vlog(cmd, "collected %d item(s) from repeated --item flags", len(items))

			fmt.Fprintf(cmd.Writer, "🧳 Packing your bag for %s...\n", destination)
			if len(items) == 0 {
				fmt.Fprintln(cmd.Writer, "  ...but you didn't pack anything!")
				fmt.Fprintln(cmd.Writer, "  Try: demo-cli pack -i socks -i towel -i snacks")
				return nil
			}
			for i, item := range items {
				fmt.Fprintf(cmd.Writer, "  %d. %s ✓\n", i+1, item)
			}
			fmt.Fprintf(cmd.Writer, "All set — %d item(s). Don't forget your towel. 🚀\n", len(items))
			return nil
		},
	}
}
