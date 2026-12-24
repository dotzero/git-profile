package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"charm.land/huh/v2"
	"github.com/matryer/is"

	"github.com/dotzero/git-profile/internal/config"
)

func TestRegisterFlagsAddsDirectoryFlag(t *testing.T) {
	is := is.New(t)

	cmd := New()
	cmd.registerFlags()

	flag := cmd.PersistentFlags().Lookup("directory")

	is.True(flag != nil)
	is.Equal(flag.Shorthand, "C")
}

func TestConfigCommandPersistsGlobalManagedKeys(t *testing.T) {
	is := is.New(t)
	cfg := config.New()
	path := filepath.Join(t.TempDir(), "profiles.json")
	var output bytes.Buffer

	cmd := configCommand(cfg, func(initial, available []string, _ io.Reader, _ io.Writer) ([]string, error) {
		is.Equal(initial, []string{"user.name", "user.email"})
		is.True(slices.Contains(available, "core.editor"))
		return []string{"core.editor"}, nil
	})
	cmd.Flags().String("config", "", "")
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--config", path})

	is.NoErr(cmd.Execute())
	is.Equal(cfg.GetManagedKeys(), []string{"user.name", "user.email", "core.editor"})

	loaded := config.New()
	is.NoErr(loaded.Load(path))
	is.Equal(loaded.GetManagedKeys(), []string{"user.name", "user.email", "core.editor"})
	is.True(strings.Contains(output.String(), "Successfully updated managed Git config keys."))
}

func TestConfigCommandAbortDoesNotSave(t *testing.T) {
	is := is.New(t)
	cfg := config.New()
	path := filepath.Join(t.TempDir(), "profiles.json")
	var output bytes.Buffer

	cmd := configCommand(cfg, func(_, _ []string, _ io.Reader, _ io.Writer) ([]string, error) {
		return nil, huh.ErrUserAborted
	})
	cmd.Flags().String("config", "", "")
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--config", path})

	is.NoErr(cmd.Execute())
	is.True(strings.Contains(output.String(), "Config selection cancelled."))
	_, err := os.Stat(path)
	is.True(os.IsNotExist(err))
}

func TestConfigCommandReturnsErrorOnSaveFailure(t *testing.T) {
	is := is.New(t)
	cfg := config.New()
	dirPath := t.TempDir()

	cmd := configCommand(cfg, func(_, _ []string, _ io.Reader, _ io.Writer) ([]string, error) {
		return []string{"core.editor"}, nil
	})
	cmd.Flags().String("config", "", "")
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"--config", dirPath})

	err := cmd.Execute()
	is.True(err != nil)
	is.True(strings.Contains(err.Error(), "unable to save config file"))
}

func TestServiceCommandsSkipConfig(t *testing.T) {
	commands := [][]string{
		{"version"},
		{"completion", "bash"},
		{"completion", "zsh"},
		{"completion", "fish"},
		{"completion", "powershell"},
	}

	for _, args := range commands {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			is := is.New(t)
			dir := t.TempDir()
			validConfig := filepath.Join(dir, "valid.json")
			is.NoErr(os.WriteFile(validConfig, []byte(`{"profiles":{}}`), 0o600))

			baseline := cliExitTestCommand(dir, validConfig, args...)
			wantOutput, err := baseline.Output()
			is.NoErr(err)
			is.True(len(wantOutput) > 0)

			for _, state := range []string{"broken", "missing"} {
				t.Run(state, func(t *testing.T) {
					is := is.New(t)
					filename := filepath.Join(t.TempDir(), "profiles.json")
					brokenConfig := []byte("{broken")

					if state == "broken" {
						is.NoErr(os.WriteFile(filename, brokenConfig, 0o600))
					}

					child := cliExitTestCommand(dir, filename, args...)
					child.Dir = dir

					var stderr bytes.Buffer

					child.Stderr = &stderr
					output, err := child.Output()
					is.NoErr(err)
					is.Equal(child.ProcessState.ExitCode(), 0)
					is.Equal(output, wantOutput)
					is.Equal(stderr.String(), "")

					after, err := os.ReadFile(filename)
					if state == "broken" {
						is.NoErr(err)
						is.Equal(after, brokenConfig)
					} else {
						is.True(os.IsNotExist(err))
					}
				})
			}
		})
	}
}

func TestProfileCommandsRejectBrokenConfig(t *testing.T) {
	commands := [][]string{
		{"list"},
		{"current"},
		{"use", "work"},
		{"unuse", "work"},
		{"export", "work"},
		{"import", "work", `{}`},
		{"add", "work", "user.email", "work@example.com"},
		{"del", "work"},
	}

	for _, args := range commands {
		t.Run(args[0], func(t *testing.T) {
			is := is.New(t)
			dir := t.TempDir()
			filename := filepath.Join(dir, "profiles.json")
			brokenConfig := []byte("{broken")
			is.NoErr(os.WriteFile(filename, brokenConfig, 0o600))

			child := cliExitTestCommand(dir, filename, args...)

			var stdout, stderr bytes.Buffer

			child.Stdout = &stdout
			child.Stderr = &stderr
			is.True(child.Run() != nil)
			is.Equal(child.ProcessState.ExitCode(), 1)
			is.True(strings.Contains(stderr.String(), "Unable to load config:"))
			is.Equal(stdout.String(), "")

			after, err := os.ReadFile(filename)
			is.NoErr(err)
			is.Equal(after, brokenConfig)
		})
	}
}
