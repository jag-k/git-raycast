package cmd

import (
	"git-raycast/git-raycast/config"

	"github.com/spf13/cobra"
)

var (
	version        string
	verbose        bool
	raycastVersion string
	delivery       string

	rootCmd = &cobra.Command{
		Use:   "git-raycast",
		Short: "Automate git using Raycast AI",
		Long:  "Automate git using Raycast AI",
	}
)

func Execute() error {
	return rootCmd.Execute()
}

func SetVersion(v string) {
	version = v
	rootCmd.Version = version
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "V", false, "Send raycast url to output")
	rootCmd.PersistentFlags().StringVar(&raycastVersion, "raycast-version", "", "Raycast version to open: stable or beta (env: GIT_RAYCAST_VERSION)")
	cobra.CheckErr(rootCmd.RegisterFlagCompletionFunc("raycast-version", cobra.FixedCompletions(
		[]string{config.RaycastVersionStable, config.RaycastVersionBeta},
		cobra.ShellCompDirectiveNoFileComp,
	)))
	rootCmd.PersistentFlags().StringVar(&delivery, "delivery", "", "How to pass changes to Raycast: argument, clipboard, or clipboard-restore (env: GIT_RAYCAST_DELIVERY)")
	cobra.CheckErr(rootCmd.RegisterFlagCompletionFunc("delivery", cobra.FixedCompletions(
		[]string{
			string(config.DeliveryArgument) + "\tpass changes in the deeplink",
			string(config.DeliveryClipboard) + "\tcopy changes, the AI command reads {clipboard}",
			string(config.DeliveryClipboardRestore) + "\tlike clipboard, then restore the previous clipboard",
		},
		cobra.ShellCompDirectiveNoFileComp,
	)))
	rootCmd.SetHelpCommand(&cobra.Command{Hidden: true})
}
