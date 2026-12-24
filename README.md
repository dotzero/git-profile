# Git Profile

[![build](https://github.com/dotzero/git-profile/actions/workflows/ci.yml/badge.svg)](https://github.com/dotzero/git-profile/actions/workflows/ci.yml)
[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/dotzero/git-profile/blob/master/LICENSE)

Git Profile helps you manage multiple Git identities and switch between them per repository.

![](./demo/demo.gif)

## Installation

### Homebrew

```bash
brew install dotzero/tap/git-profile
```

### Prebuilt binaries

Download a binary from the [releases](https://github.com/dotzero/git-profile/releases) page and place it in a directory listed in `$PATH`.

### Build from source

```bash
go install github.com/dotzero/git-profile@latest
```

The binary will be installed to `$GOBIN` or `$GOPATH/bin`.

## Quick start

Create a profile in interactive mode:

```bash
git-profile add
```

Apply a profile in the current Git repository:

```bash
git-profile use
```

Apply a profile from outside the repository:

```bash
git-profile -C /path/to/repo use home
```

## Usage

### `add`

Add a key to a profile or update an existing one:

```bash
git-profile add work user.name "John Doe"
git-profile add work user.email work@example.com
git-profile add work user.signingkey AAAAAAAA
```

Select additional keys with `git-profile config` before adding them.

Run without arguments to start interactive mode:

```bash
git-profile add
```

Interactive mode asks for a profile name and values for every config key selected with `git-profile config`.
`user.name` and `user.email` are always selected and required. Other values are optional; leave one empty to remove that key from the profile. For an existing profile, current values are prefilled.

### `config`

Choose which supported Git config keys are managed and requested when creating or updating profiles:

```bash
git-profile config
```

The selection is saved globally in the config file. `user.name` and `user.email` are always managed and cannot be removed. Selecting `commit.gpgsign` also selects `user.signingkey`. Existing profiles remain intact, but `use` applies only keys in the current managed-key selection.

### `list`

Show all available profiles:

```bash
git-profile list
```

### `del`

Delete a profile or a specific key from a profile:

```bash
git-profile del
git-profile del work
git-profile del work user.email
```

When called without arguments, `del` opens an interactive profile selector and deletes the selected profile.
Press `Esc` or `Ctrl+C` to cancel.

### `use`

Apply a profile to the current Git repository:

```bash
git-profile use work
```

Under the hood, this writes local Git config values, for example:

```bash
git config --local user.name "John Doe"
git config --local user.email work@example.com
git config --local user.signingkey AAAAAAAA
```

When switching profiles, Git Profile removes local keys listed in the previous profile that are absent from the selected profile.

Run without arguments to select a profile interactively:

```bash
git-profile use
```

`use` must be executed inside a Git repository.

### `unuse`

Remove the applied profile entries from the current Git repository:

```bash
git-profile unuse work
```

Under the hood, this unsets the local Git config values, for example:

```bash
git config --local --unset-all user.name
git config --local --unset-all user.email
git config --local --unset-all user.signingkey
```

Run without arguments to remove the currently applied profile:

```bash
git-profile unuse
```

`unuse` must be executed inside a Git repository.

### `current`

Show the currently selected profile for the current repository:

```bash
git-profile current
```

## AI agents

Install the skill that teaches compatible coding agents to manage Git Profile safely:

```bash
npx skills add dotzero/git-profile
```

To install it globally for Codex without prompts:

```bash
npx skills add dotzero/git-profile --skill git-profile --agent codex --global --yes
```

## Config file

By default, Git Profile looks for profiles in this order:

1. `$XDG_CONFIG_HOME/git-profile/config.json` (or `~/.config/git-profile/config.json`)
2. `~/.gitprofile` (legacy path and array-based format)

New installs create the XDG config file in the map-based format.
Existing `~/.gitprofile` files stay in the legacy array-based format and are not rewritten in place.
The global `managedKeys` setting is stored alongside `profiles`; older config files default to the required identity keys and preserve keys already present in existing profiles.

To copy a legacy config to the XDG path in map format:

```bash
git-profile migrate
```

The legacy file is kept. After migration, the XDG file takes priority.
Use `--force` to overwrite an existing XDG config file.

You can override the path with:

```bash
git-profile --config /path/to/file add work user.email work@example.com
```

Paths are normalized for the current operating system, and `~` paths are expanded for both slash styles.

## Shell Completion

Shell completion is available for `git-profile`.

Note: use `git-profile ...`, not `git profile ...`, when generating or using completion.

### Bash

Requires [bash-completion](https://github.com/scop/bash-completion).

```bash
source <(git-profile completion bash)
```

To install permanently:

```bash
git-profile completion bash | sudo tee /etc/bash_completion.d/git-profile
```

On macOS:

```bash
git-profile completion bash > $(brew --prefix)/etc/bash_completion.d/git-profile
```

### Zsh

```bash
mkdir -p ~/.zsh/completions
git-profile completion zsh > ~/.zsh/completions/_git-profile
echo 'fpath=(~/.zsh/completions $fpath)' >> ~/.zshrc
echo 'autoload -U compinit && compinit' >> ~/.zshrc
source ~/.zshrc
```

### Fish

```bash
git-profile completion fish | source
git-profile completion fish > ~/.config/fish/completions/git-profile.fish
```

## License

[MIT](https://opensource.org/license/mit)
