package ui

import (
	"fmt"
	"testing"

	"charm.land/huh/v2"
	"github.com/matryer/is"
)

func TestSelectProfileNoProfiles(t *testing.T) {
	is := is.New(t)

	_, err := SelectProfile(nil, nil, nil)

	is.True(err != nil)
	is.Equal(err.Error(), "There are no available profiles")
}

func TestIsAborted(t *testing.T) {
	is := is.New(t)

	is.True(IsAborted(huh.ErrUserAborted))
	is.True(IsAborted(fmt.Errorf("wrapped: %w", huh.ErrUserAborted)))
	is.True(!IsAborted(fmt.Errorf("other error")))
}

func TestEnsureRequiredKeys(t *testing.T) {
	is := is.New(t)

	is.Equal(ensureRequiredKeys([]string{"core.editor", "user.email", "core.editor"}), []string{
		"user.name",
		"user.email",
		"core.editor",
	})
}

func TestManagedKeysKeyMapShowsSpaceForToggle(t *testing.T) {
	is := is.New(t)

	keyMap := managedKeysKeyMap()

	help := keyMap.MultiSelect.Toggle.Help()
	is.Equal(help.Key, "space")
	is.Equal(help.Desc, "toggle")

	is.Equal(keyMap.Quit.Keys(), []string{"ctrl+c", "esc"})
	quitHelp := keyMap.Quit.Help()
	is.Equal(quitHelp.Key, "esc")
	is.Equal(quitHelp.Desc, "cancel")
}
