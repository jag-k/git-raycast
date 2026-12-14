package config

import (
	"fmt"
	"os"
	"time"

	"git-raycast/git-raycast/git"
)

const (
	RaycastVersionStable = "stable"
	RaycastVersionBeta   = "beta"

	GitConfigRaycastVersion        = "git-raycast.raycast-version"
	GitConfigMessageChanges        = "git-raycast.message.changes"
	GitConfigDelivery              = "git-raycast.delivery"
	GitConfigClipboardRestoreDelay = "git-raycast.clipboard-restore-delay"

	DefaultClipboardRestoreDelay = 3 * time.Second

	// gitConfigMessageChangesLegacy is read when GitConfigMessageChanges is unset.
	gitConfigMessageChangesLegacy = "git-raycast.message-changes"
)

// Delivery is how the payload reaches the Raycast AI command.
type Delivery string

const (
	// DeliveryArgument passes the payload in the deeplink's arguments.
	DeliveryArgument Delivery = "argument"
	// DeliveryClipboard copies the payload and opens the deeplink without
	// arguments: the AI command reads it with {clipboard}.
	DeliveryClipboard Delivery = "clipboard"
	// DeliveryClipboardRestore works like DeliveryClipboard, then puts the
	// previous clipboard content back.
	DeliveryClipboardRestore Delivery = "clipboard-restore"
)

// Deliveries lists every Delivery value, in the order help and completion show them.
var Deliveries = []Delivery{DeliveryArgument, DeliveryClipboard, DeliveryClipboardRestore}

type StringSetting struct {
	EnvVar string
	GitKey string
	// LegacyGitKey is the key used before settings moved into command
	// subsections. It is read when GitKey is unset.
	LegacyGitKey string
	Default      string
}

// Command holds the settings of one git-raycast command. They live in the
// command's subsection of git config: [git-raycast "message"].
type Command struct {
	Name StringSetting
	// DeliveryGitKey overrides git-raycast.delivery for this command.
	DeliveryGitKey string
}

var (
	MessageCommand = Command{
		Name: StringSetting{
			EnvVar:       "GIT_RAYCAST_MESSAGE_NAME",
			GitKey:       "git-raycast.message.name",
			LegacyGitKey: "git-raycast.message-name",
			Default:      "git-commit-message",
		},
		DeliveryGitKey: "git-raycast.message.delivery",
	}
	SummaryCommand = Command{
		Name: StringSetting{
			EnvVar:       "GIT_RAYCAST_SUMMARY_NAME",
			GitKey:       "git-raycast.summary.name",
			LegacyGitKey: "git-raycast.summary-name",
			Default:      "daily-summary",
		},
		DeliveryGitKey: "git-raycast.summary.delivery",
	}
	MRPRSummaryCommand = Command{
		Name: StringSetting{
			EnvVar:       "GIT_RAYCAST_MR_PR_SUMMARY_NAME",
			GitKey:       "git-raycast.mr-pr-summary.name",
			LegacyGitKey: "git-raycast.mr-pr-summary-name",
			Default:      "mr-pr-summary",
		},
		DeliveryGitKey: "git-raycast.mr-pr-summary.delivery",
	}
)

// RaycastVersion returns the configured Raycast version.
// Priority: 1. flag value, 2. environment variable, 3. git config, 4. stable.
func RaycastVersion(flagValue string) (string, error) {
	gitConfigValue, err := git.GetConfig(GitConfigRaycastVersion)
	if err != nil {
		return "", err
	}

	return firstNonEmpty(flagValue, os.Getenv("GIT_RAYCAST_VERSION"), gitConfigValue, RaycastVersionStable), nil
}

// MessageChanges returns the selected commit-message diff mode.
// Priority: 1. explicitly set flag, 2. git config, 3. auto.
func MessageChanges(flagValue string, flagChanged bool) (git.DiffMode, error) {
	if flagChanged {
		return git.DiffMode(flagValue), nil
	}

	gitConfigValue, err := firstGitConfig(GitConfigMessageChanges, gitConfigMessageChangesLegacy)
	if err != nil {
		return "", err
	}

	return git.DiffMode(firstNonEmpty(gitConfigValue, string(git.DiffModeAuto))), nil
}

// DeliveryFor returns how the command passes its payload to Raycast.
// Priority: 1. flag value, 2. environment variable, 3. the command's git config,
// 4. git-raycast.delivery, 5. argument.
func DeliveryFor(command Command, flagValue string) (Delivery, error) {
	commandValue, err := git.GetConfig(command.DeliveryGitKey)
	if err != nil {
		return "", err
	}

	globalValue, err := git.GetConfig(GitConfigDelivery)
	if err != nil {
		return "", err
	}

	delivery := Delivery(firstNonEmpty(flagValue, os.Getenv("GIT_RAYCAST_DELIVERY"), commandValue, globalValue, string(DeliveryArgument)))
	for _, known := range Deliveries {
		if delivery == known {
			return delivery, nil
		}
	}

	return "", fmt.Errorf("invalid delivery %q: must be one of %v", delivery, Deliveries)
}

// ClipboardRestoreDelay returns how long to wait before putting the previous
// clipboard content back. Raycast must read the payload within that time.
func ClipboardRestoreDelay() (time.Duration, error) {
	value, err := git.GetConfig(GitConfigClipboardRestoreDelay)
	if err != nil || value == "" {
		return DefaultClipboardRestoreDelay, err
	}

	delay, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", GitConfigClipboardRestoreDelay, value, err)
	}

	return delay, nil
}

// CommandName returns the configured Raycast command name.
// Priority: 1. positional argument, 2. environment variable, 3. git config, 4. default.
func CommandName(setting StringSetting, args []string, argIndex int) (string, error) {
	if len(args) > argIndex {
		return args[argIndex], nil
	}

	gitConfigValue, err := firstGitConfig(setting.GitKey, setting.LegacyGitKey)
	if err != nil {
		return "", err
	}

	return firstNonEmpty(os.Getenv(setting.EnvVar), gitConfigValue, setting.Default), nil
}

// firstGitConfig returns the value of the first git config key that is set.
func firstGitConfig(keys ...string) (string, error) {
	for _, key := range keys {
		if key == "" {
			continue
		}

		value, err := git.GetConfig(key)
		if err != nil || value != "" {
			return value, err
		}
	}

	return "", nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}

	return ""
}
