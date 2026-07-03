package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"
)

// greetCommand demonstrates the two most fundamental inputs a CLI receives:
//
//   - ARGUMENTS: the positional words after the command (`demo-cli greet Ada Grace`)
//   - FLAGS:     named options like `--loud`, `--times 3`, `--greeting Howdy`
//
// It also shows off flag aliases, default values, and reading a flag from an
// environment variable.
func greetCommand() *cli.Command {
	return &cli.Command{
		Name:      "greet",
		Aliases:   []string{"hi", "hello"},
		Usage:     "say hello to some people (a lesson in arguments and flags)",
		ArgsUsage: "[names...]",
		Description: `LESSON: arguments vs. flags.

The words WITHOUT a leading dash are ARGUMENTS — here, the names to greet.
The words WITH a dash are FLAGS — named knobs that tweak behaviour.

   demo-cli greet Ada Grace --loud --times 2
            ^^^^^ ^^^^^^^^^^ ^^^^^^ ^^^^^^^^^
            cmd   arguments  bool   int flag with a value

The --greeting flag can also be set from the DEMO_GREETING environment
variable — try:  DEMO_GREETING=Howdy demo-cli greet Sam`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "loud",
				Aliases: []string{"l"},
				Usage:   "GREET IN ALL CAPS BECAUSE WE ARE VERY EXCITED",
			},
			&cli.IntFlag{
				Name:    "times",
				Aliases: []string{"t"},
				Value:   1, // the default: greet once
				Usage:   "how many times to greet each person",
			},
			&cli.StringFlag{
				Name:    "greeting",
				Aliases: []string{"g"},
				Value:   "Hello",
				// Sources lets a flag fall back to an environment variable when
				// the user doesn't pass it explicitly. Command line wins over env.
				Sources: cli.EnvVars("DEMO_GREETING"),
				Usage:   "the greeting word to use",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			banner(cmd)

			// cmd.Args() holds the positional arguments. If nobody was named,
			// we default to greeting the whole world. Nobody left behind.
			names := cmd.Args().Slice()
			if len(names) == 0 {
				names = []string{"world"}
				vlog(cmd, "no names given, so I'm greeting the whole 'world'")
			}

			greeting := cmd.String("greeting")
			times := cmd.Int("times")
			vlog(cmd, "greeting=%q times=%d loud=%t (flags win over env vars)", greeting, times, cmd.Bool("loud"))

			for _, name := range names {
				line := fmt.Sprintf("%s, %s!", greeting, name)
				if cmd.Bool("loud") {
					line = strings.ToUpper(line) + " 📣"
				}
				for i := 0; i < times; i++ {
					fmt.Fprintln(cmd.Writer, line)
				}
			}
			return nil
		},
	}
}
