package oldconfig

import (
	"encoding/json"
	"os"
)

// OldEntry is a single key/value pair in the legacy config file format.
type OldEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// OldConfig is the legacy array-based config storage for ~/.gitprofile.
type OldConfig struct {
	Profiles    map[string][]OldEntry `json:"profiles"`
	ManagedKeys []string              `json:"managedKeys,omitempty"`
}

// New initializes and returns a new OldConfig.
func New() *OldConfig {
	return &OldConfig{
		Profiles: make(map[string][]OldEntry),
	}
}

// Save stores profiles to json file
func (c *OldConfig) Save(filename string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0o644) //nolint:gosec
}
