package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

// lesson is a tiny teaching subcommand: a title and a body of wisdom.
type lesson struct {
	name    string
	aliases []string
	title   string
	body    string
}

var lessons = []lesson{
	{
		name:    "args",
		aliases: []string{"arguments"},
		title:   "Arguments — the positional words",
		body: `Arguments are the plain words after your command, with no dashes:

    demo-cli greet Ada Grace
             ^^^^^ ^^^^^^^^^
             cmd   two arguments

Their MEANING comes from their POSITION. The first is one thing, the
second another. Order matters. Think of them as the required ingredients.`,
	},
	{
		name:    "flags",
		aliases: []string{"options"},
		title:   "Flags — the named knobs",
		body: `Flags are named options that start with - or --:

    demo-cli greet Ada --loud --times 3
                       ^^^^^^ ^^^^^^^^^
                       bool   value flag

- Bool flags are switches: present = on (--loud).
- Value flags carry data: --times 3, --greeting Howdy.
- Short aliases can be mashed together: -vs == -v -s.
- Order does NOT matter for flags, unlike arguments.`,
	},
	{
		name:    "subcommands",
		aliases: []string{"commands", "sub"},
		title:   "Subcommands — verbs within verbs",
		body: `Big tools organise features into subcommands, which can nest:

    demo-cli learn flags
             ^^^^^ ^^^^^
             group leaf

You're inside one right now! Each subcommand can have its own flags,
its own help, and its own children. It's commands all the way down.`,
	},
	{
		name:    "env",
		aliases: []string{"environment"},
		title:   "Environment variables — invisible input",
		body: `A flag can quietly read its default from the environment:

    DEMO_GREETING=Howdy demo-cli greet Sam
    => Howdy, Sam!

The command line always wins over the environment, which always wins
over the built-in default. This lets you set-and-forget config without
typing the same flag a hundred times.`,
	},
	{
		name:    "completion",
		aliases: []string{"comp", "tab"},
		title:   "Completion — the <TAB> that reads your mind",
		body: `Shell completion suggests commands, flags and values when you press
<TAB>. demo-cli ships completion scripts for every major shell:

    demo-cli completion bash
    demo-cli completion zsh
    demo-cli completion fish
    demo-cli completion pwsh

The fastest way to install them is the sibling tool 'comp':

    comp demo-cli

...which detects your shell and drops the script in the right place.
Then ` + "`demo-cli joke -c <TAB>`" + ` will list every joke category for you.`,
	},
}

// learnCommand builds a parent command whose children are bite-sized lessons.
// This is the canonical demonstration of nested subcommands.
func learnCommand() *cli.Command {
	children := make([]*cli.Command, 0, len(lessons))
	for _, l := range lessons {
		l := l // capture per iteration
		children = append(children, &cli.Command{
			Name:    l.name,
			Aliases: l.aliases,
			Usage:   l.title,
			Action: func(ctx context.Context, cmd *cli.Command) error {
				banner(cmd)
				fmt.Fprintf(cmd.Writer, "📖 %s\n\n", l.title)
				fmt.Fprintln(cmd.Writer, l.body)
				return nil
			},
		})
	}

	return &cli.Command{
		Name:  "learn",
		Usage: "guided lessons on CLI fundamentals (a lesson in subcommands)",
		Description: `LESSON: subcommands.

` + "`learn`" + ` does nothing by itself — it's a container for smaller lessons.
Pick a topic:

    demo-cli learn args
    demo-cli learn flags
    demo-cli learn subcommands
    demo-cli learn env
    demo-cli learn completion

Each is its own subcommand with its own help. Run ` + "`demo-cli learn --help`" + `
to see them all.`,
		Commands: children,
		// If someone runs `demo-cli learn` with no topic, give a syllabus
		// instead of an error.
		Action: func(ctx context.Context, cmd *cli.Command) error {
			banner(cmd)
			fmt.Fprintln(cmd.Writer, "🎓 Welcome to CLI school. Choose a lesson:")
			fmt.Fprintln(cmd.Writer)
			for _, l := range lessons {
				fmt.Fprintf(cmd.Writer, "  demo-cli learn %-12s – %s\n", l.name, l.title)
			}
			fmt.Fprintln(cmd.Writer)
			fmt.Fprintln(cmd.Writer, "Tip: run them in order for the full tour. Class dismissed early if you're a natural.")
			return nil
		},
	}
}
