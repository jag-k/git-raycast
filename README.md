# Git with Raycast AI

Automate git using Raycast AI!

## Installation

### Homebrew

```shell
brew install jag-k/tap/git-raycast
```

### Scoop

```powershell
scoop bucket add jag-k https://github.com/jag-k/scoop-bucket
scoop install jag-k/git-raycast
```

### Manual

Download latest build from [Releases](https://github.com/jag-k/git-raycast/releases) and install it in any directory in
your PATH:

- macOS: `git-raycast.tar.gz` (universal binary for Intel and Apple Silicon)
- Windows: `git-raycast_windows_amd64.zip` or `git-raycast_windows_arm64.zip`

### Shell completion

Homebrew installs completions for Bash, Zsh and Fish automatically. Scoop cannot set up PowerShell completion by
itself; for it, and for a manual install, generate the script with `git-raycast completion <shell>`. For example, in
PowerShell:

```powershell
git-raycast completion powershell | Out-String | Invoke-Expression
```

Add that line to your `$PROFILE` to load it in every session.

## Usage

```shell
git-raycast
# OR
git raycast
```

### Supported commands

- [`message` - Create commit message based on changes](https://github.com/jag-k/git-raycast/wiki/Commands#message)
- [`mr`/`pr` - Generate MR/PR Summary message](https://github.com/jag-k/git-raycast/wiki/Commands#mr-pr-sumary)
- [`summary` - Create daily summary based on changes since yesterday](https://github.com/jag-k/git-raycast/wiki/Commands#summary)

### Commit message changes

By default, `message` generates a commit message from staged changes. If nothing is staged, it falls back to unstaged changes:

```shell
git-raycast message
```

Use `--changes` to select changes explicitly:

```shell
git-raycast message --changes stage   # staged changes only
git-raycast message --changes unstage # unstaged changes only
git-raycast message --changes all     # both, labeled as separate sections
```

Set the default globally or for the current repository with Git config:

```shell
git config --global git-raycast.message.changes stage
git config git-raycast.message.changes all
```

The `--changes` flag takes priority over Git config, including when explicitly set to `auto`.

### Raycast version

By default, `git-raycast` opens commands in stable Raycast:

```shell
git-raycast message
```

For Raycast beta, use:

```shell
git-raycast --raycast-version beta message
# OR
GIT_RAYCAST_VERSION=beta git-raycast message
# OR
git config --global git-raycast.raycast-version beta
```

Settings priority is: CLI argument or flag, environment variable, Git config, default value.

Raycast beta uses the `raycast-x://` scheme and expects command arguments as URL-encoded JSON. The decoded arguments payload is:

```json
{"diff":"..."}
```

Which is opened as:

```text
raycast-x://extensions/raycast/ai/{command-name}?arguments=%7B%22diff%22%3A%22...%22%7D
```

For stable Raycast, the argument is passed as plain text in `arguments`.

### Delivery

By default, changes are passed to Raycast in the deeplink's `arguments`. Long diffs make long URLs, so there are two
clipboard modes:

| Delivery            | What happens                                                                                |
|---------------------|---------------------------------------------------------------------------------------------|
| `argument`          | Changes go into the deeplink (default)                                                       |
| `clipboard`         | Changes are copied to the clipboard and the AI command is opened without arguments          |
| `clipboard-restore` | Like `clipboard`, then the previous clipboard content is put back after a short delay       |

In both clipboard modes, the AI command's prompt must read the changes with the `{clipboard}` placeholder instead of
an argument.

```shell
git-raycast --delivery clipboard-restore message
# OR
GIT_RAYCAST_DELIVERY=clipboard git-raycast message
# OR, for every command
git config --global git-raycast.delivery clipboard-restore
# OR, for one command: message, summary or mr-pr-summary
git config --global git-raycast.message.delivery clipboard
```

The last command stores the setting in the command's own subsection of `~/.gitconfig`:

```ini
[git-raycast "message"]
    delivery = clipboard
```

Priority is: `--delivery` flag, `GIT_RAYCAST_DELIVERY`, the command's Git config, `git-raycast.delivery`, `argument`.

`clipboard-restore` keeps the previous content in every format it had (text, rich text, images, files) and restores it
after 3 seconds. Raycast must read the clipboard within that time; to change the delay:

```shell
git config --global git-raycast.clipboard-restore-delay 5s
```

The previous content is not restored if something else was copied meanwhile, or if a password manager marked it as
sensitive.

Command names can also be configured with Git config:

```shell
git config --global git-raycast.message.name git-commit-message
git config --global git-raycast.summary.name daily-summary
git config --global git-raycast.mr-pr-summary.name mr-pr-summary
```

Omit `--global` to set a value only for the current repository.

Each command keeps its settings in its own subsection of Git config:

```ini
[git-raycast]
    raycast-version = beta
    delivery = clipboard-restore

[git-raycast "message"]
    name = git-commit-message
    changes = auto
    delivery = clipboard
```

The keys used before 0.7 (`git-raycast.message-name`, `git-raycast.summary-name`, `git-raycast.mr-pr-summary-name` and
`git-raycast.message-changes`) are still read when the new key is not set.

## Development

Requirements:

- [Go](https://golang.org/dl/) version 1.27 or higher

Install dependencies:

```shell
go mod download
```

Build:

```shell
go build -o ./bin/git-raycast ./git-raycast
```

Run:

```shell
./bin/git-raycast
# or
go run ./git-raycast
```

## License

[MIT](LICENSE)
