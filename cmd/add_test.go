package cmd

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/huh/v2"
	"github.com/matryer/is"

	"github.com/dotzero/git-profile/internal/config"
	"github.com/dotzero/git-profile/internal/ui"
)

func TestAdd(t *testing.T) {
	is := is.New(t)

	cfg := &storageMock{
		SaveFunc: func(filename string) error {
			return nil
		},
		StoreFunc: func(profile string, key string, value string) {},
	}

	var b bytes.Buffer

	cmd := Add(cfg)

	cmd.SetOut(&b)
	cmd.SetArgs([]string{"profile", "key", "value"})
	err := cmd.Execute()

	is.NoErr(err)
	is.Equal(trim(b.String()), "Successfully stored `key=value` to `profile` profile.")
}

func TestAddRejectsPartialArgs(t *testing.T) {
	is := is.New(t)

	cmd := Add(&storageMock{})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"profile"})

	err := cmd.Execute()

	is.True(err != nil)
	is.True(strings.Contains(err.Error(), "accepts either no arguments for interactive mode or exactly 3 arguments"))
}

func TestAddInteractiveStoresOnlyChangedFilledValues(t *testing.T) {
	is := is.New(t)

	cfg := &storageMock{
		LookupFunc: func(name string) (config.Entry, bool) {
			return config.Entry{
				userNameKey:  "Jane Doe",
				userEmailKey: "old@example.com",
			}, true
		},
		SaveFunc: func(filename string) error {
			return nil
		},
		StoreFunc: func(profile string, key string, value string) {},
	}

	var b bytes.Buffer

	cmd := addCommand(
		cfg,
		func(_ io.Reader, _ io.Writer) (string, error) {
			return "work", nil
		},
		func(initial ui.ProfileFormData, _ io.Reader, _ io.Writer) (ui.ProfileFormData, error) {
			is.Equal(initial.Profile, "work")
			is.Equal(initial.Values[userNameKey], "Jane Doe")
			is.Equal(initial.Values[userEmailKey], "old@example.com")

			return ui.ProfileFormData{
				Profile: "work",
				Values: map[string]string{
					userNameKey:  "Jane Doe",
					userEmailKey: "new@example.com",
				},
			}, nil
		},
	)
	cmd.SetOut(&b)
	cmd.SetArgs(nil)

	err := cmd.Execute()

	is.NoErr(err)
	is.Equal(len(cfg.StoreCalls()), 1)
	is.Equal(cfg.StoreCalls()[0].Profile, "work")
	is.Equal(cfg.StoreCalls()[0].Key, userEmailKey)
	is.Equal(cfg.StoreCalls()[0].Value, "new@example.com")
	is.Equal(len(cfg.SaveCalls()), 1)
	is.Equal(trim(b.String()), "Successfully updated `work` profile.")
}

func TestAddInteractivePromptsAndStoresConfiguredKeys(t *testing.T) {
	is := is.New(t)
	cfg := config.New()
	cfg.SetManagedKeys([]string{"core.editor"})
	filename := filepath.Join(t.TempDir(), "profiles.json")
	cmd := Add(cfg)
	cmd.SetOut(io.Discard)

	err := profileUpdateEntries(
		cmd,
		cfg,
		filename,
		func(_ io.Reader, _ io.Writer) (string, error) {
			return "work", nil
		},
		func(initial ui.ProfileFormData, _ io.Reader, _ io.Writer) (ui.ProfileFormData, error) {
			is.Equal(initial.ManagedKeys, []string{"user.name", "user.email", "core.editor"})
			return ui.ProfileFormData{
				Profile: "work",
				Values: map[string]string{
					"user.name":   "Jane Doe",
					"user.email":  "jane@example.com",
					"core.editor": "vim",
				},
			}, nil
		},
	)

	is.NoErr(err)
	entries, ok := cfg.Lookup("work")
	is.True(ok)
	is.Equal(entries["user.name"], "Jane Doe")
	is.Equal(entries["user.email"], "jane@example.com")
	is.Equal(entries["core.editor"], "vim")
}

func TestAddInteractiveClearsOptionalKeyWhenEmpty(t *testing.T) {
	is := is.New(t)
	cfg := config.New()
	cfg.SetManagedKeys([]string{"user.signingkey"})
	cfg.Store("work", "user.name", "Jane Doe")
	cfg.Store("work", "user.email", "jane@example.com")
	cfg.Store("work", "user.signingkey", "OLD_KEY")

	cmd := Add(cfg)
	cmd.SetOut(io.Discard)
	filename := filepath.Join(t.TempDir(), "profiles.json")

	err := profileUpdateEntries(
		cmd,
		cfg,
		filename,
		func(_ io.Reader, _ io.Writer) (string, error) {
			return "work", nil
		},
		func(initial ui.ProfileFormData, _ io.Reader, _ io.Writer) (ui.ProfileFormData, error) {
			is.Equal(initial.Values["user.signingkey"], "OLD_KEY")
			return ui.ProfileFormData{
				Profile: "work",
				Values: map[string]string{
					"user.name":       "Jane Doe",
					"user.email":      "jane@example.com",
					"user.signingkey": "",
				},
			}, nil
		},
	)

	is.NoErr(err)
	entries, ok := cfg.Lookup("work")
	is.True(ok)
	_, hasSigningKey := entries["user.signingkey"]
	is.True(!hasSigningKey)
}

func TestAddRejectsUnmanagedKey(t *testing.T) {
	is := is.New(t)
	cfg := config.New()
	cmd := Add(cfg)
	cmd.SetOut(io.Discard)
	filename := filepath.Join(t.TempDir(), "profiles.json")

	err := profileUpdateEntry(cmd, cfg, filename, "work", "user.signingkey", "KEY123")
	is.True(err != nil)
	is.True(strings.Contains(err.Error(), "not configured for management"))

	_, ok := cfg.Lookup("work")
	is.True(!ok)
}

func TestAddRejectsEmptyRequiredKey(t *testing.T) {
	is := is.New(t)
	cfg := config.New()
	cmd := Add(cfg)
	cmd.SetOut(io.Discard)
	filename := filepath.Join(t.TempDir(), "profiles.json")

	for _, key := range []string{userNameKey, userEmailKey} {
		err := profileUpdateEntry(cmd, cfg, filename, "work", key, "   ")
		is.True(err != nil)
		is.True(strings.Contains(err.Error(), "cannot be empty"))
	}

	_, ok := cfg.Lookup("work")
	is.True(!ok)
}

func TestAddInteractiveRejectsEmptyRequiredKeyWithoutMutatingConfig(t *testing.T) {
	is := is.New(t)
	cfg := config.New()
	cfg.Store("work", userNameKey, "Old Name")
	cfg.Store("work", userEmailKey, "old@example.com")

	cmd := Add(cfg)
	cmd.SetOut(io.Discard)
	filename := filepath.Join(t.TempDir(), "profiles.json")

	err := profileUpdateEntries(
		cmd,
		cfg,
		filename,
		func(_ io.Reader, _ io.Writer) (string, error) {
			return "work", nil
		},
		func(_ ui.ProfileFormData, _ io.Reader, _ io.Writer) (ui.ProfileFormData, error) {
			return ui.ProfileFormData{
				Profile: "work",
				Values: map[string]string{
					userNameKey:  "New Name",
					userEmailKey: "",
				},
			}, nil
		},
	)

	is.True(err != nil)
	is.True(strings.Contains(err.Error(), "user.email cannot be empty"))

	entries, ok := cfg.Lookup("work")
	is.True(ok)
	is.Equal(entries[userNameKey], "Old Name")
	is.Equal(entries[userEmailKey], "old@example.com")
}

func TestAddInteractiveSkipsSaveWhenNothingChanged(t *testing.T) {
	is := is.New(t)

	cfg := &storageMock{
		LookupFunc: func(name string) (config.Entry, bool) {
			return config.Entry{
				userNameKey:  "Jane Doe",
				userEmailKey: "work@example.com",
			}, true
		},
		SaveFunc: func(filename string) error {
			return errors.New("save should not be called")
		},
		StoreFunc: func(profile string, key string, value string) {
			t.Fatalf("Store should not be called")
		},
	}

	var b bytes.Buffer

	cmd := addCommand(
		cfg,
		func(_ io.Reader, _ io.Writer) (string, error) {
			return "work", nil
		},
		func(initial ui.ProfileFormData, _ io.Reader, _ io.Writer) (ui.ProfileFormData, error) {
			is.Equal(initial.Profile, "work")

			return ui.ProfileFormData{
				Profile: "work",
				Values: map[string]string{
					userNameKey:  "Jane Doe",
					userEmailKey: "work@example.com",
				},
			}, nil
		},
	)
	cmd.SetOut(&b)
	cmd.SetArgs(nil)

	err := cmd.Execute()

	is.NoErr(err)
	is.Equal(len(cfg.StoreCalls()), 0)
	is.Equal(len(cfg.SaveCalls()), 0)
	is.Equal(trim(b.String()), "No profile changes to save.")
}

func TestAddInteractiveAbortDoesNotPrintSaveError(t *testing.T) {
	is := is.New(t)

	cfg := &storageMock{
		StoreFunc: func(profile string, key string, value string) {
			t.Fatalf("Store should not be called")
		},
		SaveFunc: func(filename string) error {
			t.Fatalf("Save should not be called")
			return nil
		},
	}

	var (
		out    bytes.Buffer
		errOut bytes.Buffer
	)

	cmd := addCommand(
		cfg,
		func(_ io.Reader, _ io.Writer) (string, error) {
			return "", huh.ErrUserAborted
		},
		func(_ ui.ProfileFormData, _ io.Reader, _ io.Writer) (ui.ProfileFormData, error) {
			t.Fatalf("PromptProfileFields should not be called")
			return ui.ProfileFormData{}, nil
		},
	)
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(nil)

	err := cmd.Execute()

	is.NoErr(err)
	is.Equal(trim(errOut.String()), "Interactive add cancelled.")
}
