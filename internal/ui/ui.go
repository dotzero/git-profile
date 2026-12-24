package ui

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"charm.land/huh/v2"
)

const (
	userNameKey  = "user.name"
	userEmailKey = "user.email"
)

// ProfileFormData contains profile values used by interactive profile forms.
type ProfileFormData struct {
	Profile     string
	ManagedKeys []string
	Values      map[string]string
}

// SelectProfile prompts the user to select a profile from the provided list.
func SelectProfile(names []string, in io.Reader, out io.Writer) (string, error) {
	if len(names) == 0 {
		return "", fmt.Errorf("There are no available profiles")
	}

	var profile string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select a profile").
				Options(huh.NewOptions(names...)...).
				Value(&profile),
		),
	).WithInput(in).WithOutput(out)

	err := form.Run()
	if err != nil {
		return "", err
	}

	return profile, nil
}

// PromptProfileName prompts the user for a profile name.
func PromptProfileName(in io.Reader, out io.Writer) (string, error) {
	var profile string

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Enter an existing profile name or a new one.").
				Value(&profile).
				Validate(func(input string) error {
					if strings.TrimSpace(input) == "" {
						return fmt.Errorf("profile name cannot be empty")
					}

					return nil
				}),
		),
	).WithInput(in).WithOutput(out)

	err := form.Run()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(profile), nil
}

// PromptProfileFields prompts the user for profile field values.
func PromptProfileFields(initial ProfileFormData, in io.Reader, out io.Writer) (ProfileFormData, error) {
	result := initial
	keys := append([]string(nil), initial.ManagedKeys...)
	if len(keys) == 0 {
		keys = []string{userNameKey, userEmailKey}
	}

	values := make([]string, len(keys))
	inputs := make([]huh.Field, 0, len(keys))
	for i, key := range keys {
		required := key == userNameKey || key == userEmailKey
		values[i] = initial.Values[key]
		title := "Value for " + key
		if !required {
			title += " (optional; leave empty to remove from profile)"
		}
		input := huh.NewInput().
			Title(title).
			Value(&values[i]).
			Validate(func(input string) error {
				if required && strings.TrimSpace(input) == "" {
					return fmt.Errorf("%s cannot be empty", key)
				}

				return nil
			})
		inputs = append(inputs, input)
	}

	form := huh.NewForm(
		huh.NewGroup(inputs...),
	).WithInput(in).WithOutput(out)

	err := form.Run()
	if err != nil {
		return ProfileFormData{}, err
	}

	result.ManagedKeys = keys
	result.Values = make(map[string]string, len(keys))
	for i, key := range keys {
		result.Values[key] = strings.TrimSpace(values[i])
	}

	return result, nil
}

// IsAborted reports whether the error represents user-initiated form cancellation.
func IsAborted(err error) bool {
	return errors.Is(err, huh.ErrUserAborted)
}

// PromptManagedKeys lets the user choose which supported Git config keys to manage.
func PromptManagedKeys(initial, available []string, in io.Reader, out io.Writer) ([]string, error) {
	selected := append([]string(nil), initial...)
	optionKeys := append([]string(nil), available...)
	known := make(map[string]bool, len(optionKeys))
	for _, key := range optionKeys {
		known[key] = true
	}
	for _, key := range initial {
		if !known[key] {
			known[key] = true
			optionKeys = append(optionKeys, key)
		}
	}
	options := huh.NewOptions(optionKeys...)
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Select Git config keys (user.name and user.email are required; user.signingkey is selected with commit.gpgsign)").
				Description("Press esc to exit without saving.").
				Options(options...).
				Value(&selected),
		),
	).WithKeyMap(managedKeysKeyMap()).WithInput(in).WithOutput(out)

	err := form.Run()
	if err != nil {
		return nil, err
	}

	return ensureRequiredKeys(selected), nil
}

func managedKeysKeyMap() *huh.KeyMap {
	keyMap := huh.NewDefaultKeyMap()
	keyMap.Quit.SetKeys("ctrl+c", "esc")
	keyMap.Quit.SetHelp("esc", "cancel")
	keyMap.MultiSelect.Toggle.SetHelp("space", "toggle")

	return keyMap
}

func ensureRequiredKeys(selected []string) []string {
	required := []string{userNameKey, userEmailKey}
	result := append([]string(nil), required...)
	seen := map[string]bool{userNameKey: true, userEmailKey: true}
	for _, key := range selected {
		if key != "" && !seen[key] {
			seen[key] = true
			result = append(result, key)
		}
	}

	return result
}
