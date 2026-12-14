package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"git-raycast/git-raycast/clipboard"
	"git-raycast/git-raycast/config"
	"git-raycast/git-raycast/utils"

	"github.com/skratchdot/open-golang/open"
)

// sendToRaycast opens the Raycast AI command and hands it the payload the way
// the configured delivery says.
func sendToRaycast(command config.Command, commandName, payload string) error {
	version, err := config.RaycastVersion(raycastVersion)
	if err != nil {
		return err
	}

	mode, err := config.DeliveryFor(command, delivery)
	if err != nil {
		return err
	}

	if mode == config.DeliveryArgument {
		return openRaycast(commandName, payload, version)
	}

	return sendThroughClipboard(mode, commandName, payload, version)
}

func sendThroughClipboard(mode config.Delivery, commandName, payload, version string) error {
	ctx := context.Background()

	var (
		snapshot clipboard.Snapshot
		delay    time.Duration
		err      error
	)
	if mode == config.DeliveryClipboardRestore {
		if delay, err = config.ClipboardRestoreDelay(); err != nil {
			return err
		}
		if snapshot, err = clipboard.Save(ctx); err != nil {
			return fmt.Errorf("read clipboard: %w", err)
		}
	}

	replaced, err := clipboard.CopyText(ctx, payload)
	if err != nil {
		return fmt.Errorf("copy to clipboard: %w", err)
	}

	if err := openRaycast(commandName, "", version); err != nil {
		return err
	}

	if mode != config.DeliveryClipboardRestore {
		return nil
	}

	if snapshot.Sensitive {
		// Putting a password back would outlive its password manager's timeout.
		fmt.Fprintln(os.Stderr, "git-raycast: the clipboard held sensitive content, so it is not restored")
		return nil
	}

	select {
	case <-replaced:
		// Something else was copied meanwhile: keep it.
		return nil
	case <-time.After(delay):
	}

	if err := clipboard.Restore(ctx, snapshot); err != nil {
		return fmt.Errorf("restore clipboard: %w", err)
	}

	return nil
}

func openRaycast(commandName, argument, version string) error {
	result, err := utils.BuildRaycastURL(commandName, argument, version)
	if err != nil {
		return err
	}

	if verbose {
		log.Println(result)
	}

	return open.Run(result)
}
