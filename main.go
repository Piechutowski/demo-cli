// demo-cli is a tiny, cheerful command-line tool whose only job in life is to
// teach you the fundamental concepts of CLIs — commands, flags, arguments,
// environment variables and shell completion — using the delightful
// github.com/urfave/cli library.
//
// It is a companion to `comp` (github.com/piechutowski/comp): because demo-cli
// speaks the `demo-cli completion <shell>` convention, you can install its
// completions with a single `comp demo-cli`.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

// version is the demo-cli release. Bump it and tell your friends.
const version = "0.1.0"

func main() {
	// The default --version flag steals the `-v` alias, but we want `-v` for
	// --verbose (much more fun). So we politely ask --version to give it back.
	cli.VersionFlag = &cli.BoolFlag{
		Name:        "version",
		Usage:       "print the version and feel a small sense of accomplishment",
		HideDefault: true,
		Local:       true,
	}

	cmd := &cli.Command{
		Name:    "demo-cli",
		Usage:   "a friendly tour guide for the wonderful world of command-line interfaces",
		Version: version,
		Description: `demo-cli is a pocket-sized teacher. Every command it ships with exists to
demonstrate ONE fundamental idea behind command-line tools, and to make you
smile while you learn it.

Try these to get started:

   demo-cli greet 世界 --loud        # arguments + flags
   demo-cli joke --category shell    # flag values (and completion!)
   demo-cli learn flags              # subcommands + built-in docs
   demo-cli pack -i socks -i towel   # repeatable "slice" flags

And because demo-cli supports the "demo-cli completion <shell>" convention,
you can wire up tab-completion in one breath:

   comp demo-cli                     # (see github.com/piechutowski/comp)
   # ...or the manual way:
   source <(demo-cli completion bash)`,
		Authors: []any{
			"The demo-cli fan club <hello@example.com>",
		},

		// This single line is what makes `demo-cli completion bash|zsh|fish|pwsh`
		// work — and therefore what makes `comp demo-cli` work. One boolean.
		// That's the whole magic trick.
		EnableShellCompletion: true,

		// Let single-letter bool flags be mashed together: `-vs` == `-v -s`.
		// Without this, urfave treats `-vs` as one unknown flag named "vs".
		UseShortOptionHandling: true,

		// Global flags live on the root command and apply to every subcommand.
		// Because they're bool flags with single-letter aliases, you can even
		// mash them together: `demo-cli -vs greet` == `demo-cli -v -s greet`.
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "verbose",
				Aliases: []string{"v"},
				Usage:   "narrate what's happening behind the curtain",
			},
			&cli.BoolFlag{
				Name:    "sparkles",
				Aliases: []string{"s"},
				Usage:   "add tasteful sparkles to the output ✨",
			},
		},

		Commands: []*cli.Command{
			greetCommand(),
			jokeCommand(),
			learnCommand(),
			packCommand(),
		},

		// If you run `demo-cli` with no command, don't just dump help and leave.
		// Be a gracious host.
		Action: func(ctx context.Context, cmd *cli.Command) error {
			banner(cmd)
			fmt.Fprintln(cmd.Writer, "Hi! I'm demo-cli, and I teach command-line fundamentals. 🎓")
			fmt.Fprintln(cmd.Writer)
			fmt.Fprintln(cmd.Writer, "You didn't give me a command, so here's the menu:")
			fmt.Fprintln(cmd.Writer)
			fmt.Fprintln(cmd.Writer, "  greet   – arguments and flags")
			fmt.Fprintln(cmd.Writer, "  joke    – flag values and completion")
			fmt.Fprintln(cmd.Writer, "  learn   – nested subcommands with built-in lessons")
			fmt.Fprintln(cmd.Writer, "  pack    – repeatable slice flags")
			fmt.Fprintln(cmd.Writer)
			fmt.Fprintln(cmd.Writer, "Run `demo-cli learn` to start the guided tour, or `demo-cli --help` for the manual.")
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		// urfave already prints most errors; this is the last line of defense.
		fmt.Fprintln(os.Stderr, "oh no:", err)
		os.Exit(1)
	}
}

// banner prints the optional sparkle line when --sparkles is set. It reads a
// *global* flag from inside any command via cmd.Bool — global flags are
// visible everywhere in the command tree.
func banner(cmd *cli.Command) {
	if cmd.Bool("sparkles") {
		fmt.Fprintln(cmd.Writer, "✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨✨")
	}
}

// vlog prints a "behind the scenes" note, but only when --verbose is active.
// Great tools explain themselves when asked and stay quiet when not.
func vlog(cmd *cli.Command, format string, args ...any) {
	if cmd.Bool("verbose") {
		fmt.Fprintf(cmd.Writer, "  \033[2m(psst: "+format+")\033[0m\n", args...)
	}
}
