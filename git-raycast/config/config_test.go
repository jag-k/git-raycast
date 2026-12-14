package config

import (
	"os"
	"strconv"
	"testing"
	"time"
)

func TestRaycastVersionDefault(t *testing.T) {
	isolateGitConfig(t)

	result, err := RaycastVersion("")
	if err != nil {
		t.Fatalf("RaycastVersion returned error: %v", err)
	}

	if result != RaycastVersionStable {
		t.Fatalf("RaycastVersion() = %q, want %q", result, RaycastVersionStable)
	}
}

func TestRaycastVersionFromGitConfig(t *testing.T) {
	isolateGitConfig(t)
	setGitConfig(t, GitConfigRaycastVersion, RaycastVersionBeta)

	result, err := RaycastVersion("")
	if err != nil {
		t.Fatalf("RaycastVersion returned error: %v", err)
	}

	if result != RaycastVersionBeta {
		t.Fatalf("RaycastVersion() = %q, want %q", result, RaycastVersionBeta)
	}
}

func TestRaycastVersionEnvTakesPriority(t *testing.T) {
	isolateGitConfig(t)
	setGitConfig(t, GitConfigRaycastVersion, RaycastVersionStable)
	t.Setenv("GIT_RAYCAST_VERSION", RaycastVersionBeta)

	result, err := RaycastVersion("")
	if err != nil {
		t.Fatalf("RaycastVersion returned error: %v", err)
	}

	if result != RaycastVersionBeta {
		t.Fatalf("RaycastVersion() = %q, want %q", result, RaycastVersionBeta)
	}
}

func TestRaycastVersionFlagTakesPriority(t *testing.T) {
	isolateGitConfig(t)
	setGitConfig(t, GitConfigRaycastVersion, RaycastVersionBeta)
	t.Setenv("GIT_RAYCAST_VERSION", RaycastVersionBeta)

	result, err := RaycastVersion(RaycastVersionStable)
	if err != nil {
		t.Fatalf("RaycastVersion returned error: %v", err)
	}

	if result != RaycastVersionStable {
		t.Fatalf("RaycastVersion() = %q, want %q", result, RaycastVersionStable)
	}
}

func TestMessageChangesDefault(t *testing.T) {
	isolateGitConfig(t)

	result, err := MessageChanges("auto", false)
	if err != nil {
		t.Fatalf("MessageChanges returned error: %v", err)
	}

	if result != "auto" {
		t.Fatalf("MessageChanges() = %q, want %q", result, "auto")
	}
}

func TestMessageChangesFromGitConfig(t *testing.T) {
	isolateGitConfig(t)
	setGitConfig(t, GitConfigMessageChanges, "all")

	result, err := MessageChanges("auto", false)
	if err != nil {
		t.Fatalf("MessageChanges returned error: %v", err)
	}

	if result != "all" {
		t.Fatalf("MessageChanges() = %q, want %q", result, "all")
	}
}

func TestMessageChangesFlagTakesPriority(t *testing.T) {
	isolateGitConfig(t)
	setGitConfig(t, GitConfigMessageChanges, "all")

	result, err := MessageChanges("auto", true)
	if err != nil {
		t.Fatalf("MessageChanges returned error: %v", err)
	}

	if result != "auto" {
		t.Fatalf("MessageChanges() = %q, want %q", result, "auto")
	}
}

func TestCommandNameDefault(t *testing.T) {
	isolateGitConfig(t)

	result, err := CommandName(MessageCommand.Name, nil, 0)
	if err != nil {
		t.Fatalf("CommandName returned error: %v", err)
	}

	if result != MessageCommand.Name.Default {
		t.Fatalf("CommandName() = %q, want %q", result, MessageCommand.Name.Default)
	}
}

func TestCommandNameFromGitConfig(t *testing.T) {
	isolateGitConfig(t)
	setGitConfig(t, MessageCommand.Name.GitKey, "custom-message")

	result, err := CommandName(MessageCommand.Name, nil, 0)
	if err != nil {
		t.Fatalf("CommandName returned error: %v", err)
	}

	if result != "custom-message" {
		t.Fatalf("CommandName() = %q, want %q", result, "custom-message")
	}
}

func TestCommandNameEnvTakesPriority(t *testing.T) {
	isolateGitConfig(t)
	setGitConfig(t, MessageCommand.Name.GitKey, "custom-message")
	t.Setenv(MessageCommand.Name.EnvVar, "env-message")

	result, err := CommandName(MessageCommand.Name, nil, 0)
	if err != nil {
		t.Fatalf("CommandName returned error: %v", err)
	}

	if result != "env-message" {
		t.Fatalf("CommandName() = %q, want %q", result, "env-message")
	}
}

func TestCommandNameArgTakesPriority(t *testing.T) {
	isolateGitConfig(t)
	setGitConfig(t, MessageCommand.Name.GitKey, "custom-message")
	t.Setenv(MessageCommand.Name.EnvVar, "env-message")

	result, err := CommandName(MessageCommand.Name, []string{"arg-message"}, 0)
	if err != nil {
		t.Fatalf("CommandName returned error: %v", err)
	}

	if result != "arg-message" {
		t.Fatalf("CommandName() = %q, want %q", result, "arg-message")
	}
}

func setGitConfig(t *testing.T, key, value string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", key)
	t.Setenv("GIT_CONFIG_VALUE_0", value)
}

func isolateGitConfig(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

func setGitConfigs(t *testing.T, pairs ...string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", strconv.Itoa(len(pairs)/2))
	for i := 0; i < len(pairs); i += 2 {
		t.Setenv("GIT_CONFIG_KEY_"+strconv.Itoa(i/2), pairs[i])
		t.Setenv("GIT_CONFIG_VALUE_"+strconv.Itoa(i/2), pairs[i+1])
	}
}

func TestDeliveryFor(t *testing.T) {
	tests := []struct {
		name    string
		flag    string
		env     string
		configs []string
		want    Delivery
	}{
		{name: "default", want: DeliveryArgument},
		{name: "global git config", configs: []string{GitConfigDelivery, "clipboard"}, want: DeliveryClipboard},
		{
			name:    "command git config beats global",
			configs: []string{GitConfigDelivery, "clipboard", MessageCommand.DeliveryGitKey, "clipboard-restore"},
			want:    DeliveryClipboardRestore,
		},
		{
			name:    "other command's git config is ignored",
			configs: []string{SummaryCommand.DeliveryGitKey, "clipboard"},
			want:    DeliveryArgument,
		},
		{
			name:    "env beats git config",
			env:     "argument",
			configs: []string{MessageCommand.DeliveryGitKey, "clipboard"},
			want:    DeliveryArgument,
		},
		{name: "flag beats env", flag: "clipboard", env: "clipboard-restore", want: DeliveryClipboard},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolateGitConfig(t)
			setGitConfigs(t, tt.configs...)
			t.Setenv("GIT_RAYCAST_DELIVERY", tt.env)

			got, err := DeliveryFor(MessageCommand, tt.flag)
			if err != nil {
				t.Fatalf("DeliveryFor returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("DeliveryFor() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDeliveryForInvalid(t *testing.T) {
	isolateGitConfig(t)
	t.Setenv("GIT_RAYCAST_DELIVERY", "")

	if _, err := DeliveryFor(MessageCommand, "pigeon"); err == nil {
		t.Fatal("DeliveryFor returned nil error for an unknown delivery")
	}
}

func TestClipboardRestoreDelay(t *testing.T) {
	isolateGitConfig(t)

	got, err := ClipboardRestoreDelay()
	if err != nil || got != DefaultClipboardRestoreDelay {
		t.Fatalf("ClipboardRestoreDelay() = %v, %v; want %v", got, err, DefaultClipboardRestoreDelay)
	}

	setGitConfig(t, GitConfigClipboardRestoreDelay, "1500ms")
	got, err = ClipboardRestoreDelay()
	if err != nil || got != 1500*time.Millisecond {
		t.Fatalf("ClipboardRestoreDelay() = %v, %v; want 1.5s", got, err)
	}

	setGitConfig(t, GitConfigClipboardRestoreDelay, "soon")
	if _, err := ClipboardRestoreDelay(); err == nil {
		t.Fatal("ClipboardRestoreDelay returned nil error for an invalid duration")
	}
}

func TestLegacyGitKeys(t *testing.T) {
	t.Run("command name from legacy key", func(t *testing.T) {
		isolateGitConfig(t)
		setGitConfig(t, "git-raycast.message-name", "legacy-message")

		got, err := CommandName(MessageCommand.Name, nil, 0)
		if err != nil || got != "legacy-message" {
			t.Fatalf("CommandName() = %q, %v; want %q", got, err, "legacy-message")
		}
	})

	t.Run("new command name key beats legacy", func(t *testing.T) {
		isolateGitConfig(t)
		setGitConfigs(t, "git-raycast.message-name", "legacy-message", "git-raycast.message.name", "new-message")

		got, err := CommandName(MessageCommand.Name, nil, 0)
		if err != nil || got != "new-message" {
			t.Fatalf("CommandName() = %q, %v; want %q", got, err, "new-message")
		}
	})

	t.Run("message changes from legacy key", func(t *testing.T) {
		isolateGitConfig(t)
		setGitConfig(t, "git-raycast.message-changes", "stage")

		got, err := MessageChanges("auto", false)
		if err != nil || got != "stage" {
			t.Fatalf("MessageChanges() = %q, %v; want %q", got, err, "stage")
		}
	})

	t.Run("new message changes key beats legacy", func(t *testing.T) {
		isolateGitConfig(t)
		setGitConfigs(t, "git-raycast.message-changes", "stage", "git-raycast.message.changes", "all")

		got, err := MessageChanges("auto", false)
		if err != nil || got != "all" {
			t.Fatalf("MessageChanges() = %q, %v; want %q", got, err, "all")
		}
	})
}
