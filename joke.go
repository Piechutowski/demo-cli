package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

// jokes maps a category to a list of (setup, punchline) pairs. Peak comedy.
var jokes = map[string][][2]string{
	"shell": {
		{"Why did the bash script go to therapy?", "It had too many unresolved arguments."},
		{"How does a shell say sorry?", "It sends its apolo-grep."},
	},
	"cli": {
		{"Why do CLI tools make great friends?", "They always respond to --help."},
		{"What's a command-line tool's favorite music?", "Anything with a good pipe-line."},
	},
	"go": {
		{"Why did the gopher bring a broom?", "To sweep up all the loose goroutines."},
		{"Why was the Go program so calm?", "It handled every err with grace."},
	},
	"completion": {
		{"Why did the tab key get a raise?", "It always completes its work."},
		{"How many chars does it take to type a long command?", "Two: tab, tab."},
	},
}

// jokeCategories returns the sorted-ish list of category names. Used both for
// telling jokes and for shell completion of the --category flag.
func jokeCategories() []string {
	return []string{"shell", "cli", "go", "completion"}
}

// jokeCommand demonstrates a flag whose VALUE comes from a fixed set of
// choices, and — crucially — how to offer tab-completion for that value.
//
// Try:  demo-cli joke --category <TAB>
// (after installing completions with `comp demo-cli`)
func jokeCommand() *cli.Command {
	return &cli.Command{
		Name:    "joke",
		Aliases: []string{"lol"},
		Usage:   "tell a nerdy joke (a lesson in flag values + completion)",
		Description: `LESSON: not all flags are on/off switches — many take a VALUE from a
known set of options, and a good CLI helps you discover those options
with shell completion.

   demo-cli joke --category shell
   demo-cli joke -c go

The --category flag below wires up a ShellComplete function, so once
completions are installed you can press <TAB> to see every category
instead of guessing.`,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "category",
				Aliases: []string{"c"},
				Value:   "cli",
				Usage:   "which flavor of joke to tell",
			},
		},
		// ShellComplete is called by the completion machinery to suggest
		// candidates for the current word. Here we print the valid categories,
		// one per line, to the root writer — exactly what the shell expects.
		ShellComplete: func(ctx context.Context, cmd *cli.Command) {
			for _, c := range jokeCategories() {
				fmt.Fprintln(cmd.Root().Writer, c)
			}
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			banner(cmd)

			category := cmd.String("category")
			vlog(cmd, "looking up jokes for category %q", category)

			set, ok := jokes[category]
			if !ok {
				fmt.Fprintf(cmd.Writer, "I don't know any %q jokes. 🙈\n", category)
				fmt.Fprintf(cmd.Writer, "Known categories: %v\n", jokeCategories())
				fmt.Fprintln(cmd.Writer, "Tip: after `comp demo-cli`, type `demo-cli joke -c ` and hit <TAB>.")
				return nil
			}

			// Deterministically pick a joke based on how many arguments were
			// passed — no randomness, so the tour is reproducible and the
			// binary stays honest. Pass extra words to rotate the joke.
			idx := cmd.Args().Len() % len(set)
			j := set[idx]
			fmt.Fprintln(cmd.Writer, j[0])
			fmt.Fprintln(cmd.Writer, "  ...", j[1])
			fmt.Fprintln(cmd.Writer, "  🥁")
			return nil
		},
	}
}
