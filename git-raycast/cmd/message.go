package cmd

import (
	"fmt"
	"git-raycast/git-raycast/config"
	"git-raycast/git-raycast/git"

	"github.com/spf13/cobra"
)

var messageChanges string

var messageCmd = &cobra.Command{
	Use:     "message [command-name]",
	Aliases: []string{"msg"},
	Short:   "Create commit message based on changes",
	Long: `Generate commit message based on not-committed changes.

The Raycast AI command name can be customized:
- By passing [command-name] argument
- By setting GIT_RAYCAST_MESSAGE_NAME environment variable
- By setting git config git-raycast.message.name
- Default: git-commit-message

Changes can be selected with --changes:
- auto (default): staged changes, or unstaged changes if nothing is staged
- stage: staged changes only
- unstage: unstaged changes only
- all: both staged and unstaged changes

The default can be configured with git config git-raycast.message.changes.
An explicitly passed --changes flag takes priority over git config.

Calling this Deep-link:
> raycast://ai-commands/{command-name}?arguments={diff}
> raycast-x://extensions/raycast/ai/{command-name}?arguments={"diff":"{diff}"} (with --raycast-version beta)
> raycast://ai-commands/{command-name} with the diff on the clipboard (with --delivery clipboard or clipboard-restore)

More info here: https://github.com/jag-k/git-raycast/wiki/Commands#message`,
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE:              runMessage,
}

func init() {
	messageCmd.Flags().StringVar(&messageChanges, "changes", string(git.DiffModeAuto), "Changes to include: auto, stage, unstage, or all")
	cobra.CheckErr(messageCmd.RegisterFlagCompletionFunc("changes", cobra.FixedCompletions(
		[]string{
			string(git.DiffModeAuto) + "\tstaged changes, or unstaged if nothing is staged",
			string(git.DiffModeStage) + "\tstaged changes only",
			string(git.DiffModeUnstage) + "\tunstaged changes only",
			string(git.DiffModeAll) + "\tboth staged and unstaged changes",
		},
		cobra.ShellCompDirectiveNoFileComp,
	)))
	rootCmd.AddCommand(messageCmd)
}

func runMessage(cmd *cobra.Command, args []string) error {
	changesMode, err := config.MessageChanges(messageChanges, cmd.Flags().Changed("changes"))
	if err != nil {
		return err
	}

	gitDiff, err := git.GetDiff(changesMode)
	if err != nil {
		return err
	}

	if gitDiff == "" {
		return fmt.Errorf("no changes found")
	}

	commandName, err := config.CommandName(config.MessageCommand.Name, args, 0)
	if err != nil {
		return err
	}

	return sendToRaycast(config.MessageCommand, commandName, gitDiff)
}
