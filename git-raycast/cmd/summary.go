package cmd

import (
	"fmt"
	"git-raycast/git-raycast/config"
	"git-raycast/git-raycast/git"

	"github.com/spf13/cobra"
)

var summaryCmd = &cobra.Command{
	Use:               "summary [command-name]",
	Short:             "Create daily summary based on changes",
	ValidArgsFunction: cobra.NoFileCompletions,
	Long: `Generate a summary of changes made in the repository since yesterday.

The Raycast AI command name can be customized:
- By passing [command-name] argument
- By setting GIT_RAYCAST_SUMMARY_NAME environment variable
- By setting git config git-raycast.summary.name
- Default: daily-summary

Calling this Deep-link:
> raycast://ai-commands/{command-name}?arguments={diff}
> raycast-x://extensions/raycast/ai/{command-name}?arguments={"diff":"{diff}"} (with --raycast-version beta)
> raycast://ai-commands/{command-name} with the diff on the clipboard (with --delivery clipboard or clipboard-restore)

More info here: https://github.com/jag-k/git-raycast/wiki/Commands#summary`,
	RunE: runSummary,
}

func init() {
	rootCmd.AddCommand(summaryCmd)
}

func runSummary(cmd *cobra.Command, args []string) error {
	// Получаем хеш последнего коммита до вчерашнего дня
	gitHash, err := git.ExecuteCommand("log", "-1", "--until=yesterday", "--pretty=format:%H")
	if err != nil {
		return err
	}

	if gitHash == "" {
		return fmt.Errorf("no commits found")
	}

	// Получаем изменения между тем коммитом и текущим состоянием
	gitDiff, err := git.ExecuteCommand("diff", gitHash, "HEAD")
	if err != nil {
		return err
	}

	commandName, err := config.CommandName(config.SummaryCommand.Name, args, 0)
	if err != nil {
		return err
	}

	return sendToRaycast(config.SummaryCommand, commandName, gitDiff)
}
