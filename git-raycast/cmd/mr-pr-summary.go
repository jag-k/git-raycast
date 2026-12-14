package cmd

import (
	"fmt"
	"git-raycast/git-raycast/config"
	"git-raycast/git-raycast/git"

	"github.com/spf13/cobra"
)

var MRPRSummaryCmd = &cobra.Command{
	Use:               "mr [target-branch] [command-name]",
	Aliases:           []string{"pr"},
	ValidArgsFunction: completeTargetBranch,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) > 2 {
			return fmt.Errorf("accepts at most 2 args, received %d", len(args))
		}
		if len(args) >= 1 {
			_, err := git.ExecuteCommand("rev-parse", "--quiet", "--verify", args[0])
			if err != nil {
				return fmt.Errorf("invalid branch name %q: %w", args[0], err)
			}
		}
		return nil
	},
	Short: "Generate MR/PR Summary message",
	Long: `Generate a Merge Request (or Pull Request) summary message based by commit messages between current branch and target branch.

By default, the target branch is ` + "`origin/main`" + `

The Raycast AI command name can be customized:
- By passing [command-name] argument
- By setting GIT_RAYCAST_MR_PR_SUMMARY_NAME environment variable
- By setting git config git-raycast.mr-pr-summary.name
- Default: mr-pr-summary

Calling this Deep-link:
> raycast://ai-commands/{command-name}?arguments={diff}
> raycast-x://extensions/raycast/ai/{command-name}?arguments={"diff":"{diff}"} (with --raycast-version beta)
> raycast://ai-commands/{command-name} with the diff on the clipboard (with --delivery clipboard or clipboard-restore)

More info here: https://github.com/jag-k/git-raycast/wiki/Commands#mr-pr-summary`,
	RunE: runMRPRSummary,
}

func init() {
	rootCmd.AddCommand(MRPRSummaryCmd)
}

func runMRPRSummary(cmd *cobra.Command, args []string) error {
	var targetBranch = "origin/main"
	if len(args) >= 1 {
		targetBranch = args[0]
	}
	gitDiff, err := git.ExecuteCommand("log", fmt.Sprintf("%s..HEAD", targetBranch), "--no-merges", "--pretty=format:%B")
	if err != nil {
		return err
	}

	if gitDiff == "" {
		return fmt.Errorf("no commits found")
	}

	commandName, err := config.CommandName(config.MRPRSummaryCommand.Name, args, 1)
	if err != nil {
		return err
	}

	return sendToRaycast(config.MRPRSummaryCommand, commandName, gitDiff)
}

// completeTargetBranch suggests branches for [target-branch] and nothing for [command-name].
func completeTargetBranch(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	branches, err := git.ListBranches()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	return branches, cobra.ShellCompDirectiveNoFileComp
}
