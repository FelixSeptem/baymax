package plugin

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const LockSchemaV1 = "plugin.lock.v1"

// LockedPlugin records one pinned plugin identity.
type LockedPlugin struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Compat  string `json:"compat"`
	Digest  string `json:"digest"`
	Source  string `json:"source"`
	Enabled bool   `json:"enabled"`
}

// Lock is the deterministic on-disk plugin lock.
type Lock struct {
	Schema  string         `json:"schema"`
	Plugins []LockedPlugin `json:"plugins"`
}

// LoadLock reads a plugin lock. A missing file yields an empty v1 lock.
func LoadLock(path string) (Lock, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Lock{Schema: LockSchemaV1}, nil
		}
		return Lock{}, err
	}
	var lock Lock
	if err := json.Unmarshal(data, &lock); err != nil {
		return Lock{}, &contractError{code: ReasonInvalidField, field: "lock", msg: "lock file is not valid JSON"}
	}
	if err := lock.Validate(); err != nil {
		return Lock{}, err
	}
	return lock, nil
}

// Validate checks lock schema, pinned digests and unique plugin names.
func (l Lock) Validate() error {
	if l.Schema != LockSchemaV1 {
		return &contractError{code: ReasonInvalidField, field: "schema", msg: "schema must be " + LockSchemaV1}
	}
	seen := make(map[string]struct{}, len(l.Plugins))
	for i, plugin := range l.Plugins {
		if plugin.Name == "" {
			return &contractError{code: ReasonMissingField, field: "plugins[" + strconv.Itoa(i) + "].name", msg: "required field is missing"}
		}
		if plugin.Digest == "" {
			return &contractError{code: ReasonMissingField, field: "plugins[" + strconv.Itoa(i) + "].digest", msg: "required field is missing"}
		}
		if !strings.HasPrefix(plugin.Digest, "sha256:") || len(strings.TrimPrefix(plugin.Digest, "sha256:")) == 0 {
			return &contractError{code: ReasonInvalidField, field: "plugins[" + strconv.Itoa(i) + "].digest", msg: "digest must use sha256:<value> format"}
		}
		if _, ok := seen[plugin.Name]; ok {
			return duplicateContribution("plugins[" + strconv.Itoa(i) + "].name")
		}
		seen[plugin.Name] = struct{}{}
	}
	return nil
}

// Save validates and atomically writes the lock in deterministic order.
func (l Lock) Save(path string) error {
	if err := l.Validate(); err != nil {
		return err
	}
	plugins := append([]LockedPlugin(nil), l.Plugins...)
	sort.Slice(plugins, func(i, j int) bool { return plugins[i].Name < plugins[j].Name })
	payload, err := json.MarshalIndent(Lock{Schema: l.Schema, Plugins: plugins}, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".plugin-lock-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	remove := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}
	if _, err := tmp.Write(payload); err != nil {
		remove()
		return err
	}
	if err := tmp.Sync(); err != nil {
		remove()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// LockFromBundle pins a validated bundle into a lock entry.
func LockFromBundle(b Bundle, enabled bool) (LockedPlugin, error) {
	validated, err := ValidateBundle(b)
	if err != nil {
		return LockedPlugin{}, err
	}
	return LockedPlugin{
		Name:    validated.Name,
		Version: validated.Version,
		Compat:  validated.Compat,
		Digest:  validated.Digest,
		Source:  validated.Source,
		Enabled: enabled,
	}, nil
}

// VerifyLockedDigest rejects a bundle whose digest drifted from the pinned one.
func VerifyLockedDigest(locked LockedPlugin, b Bundle) error {
	validated, err := ValidateBundle(b)
	if err != nil {
		return err
	}
	if locked.Digest != validated.Digest {
		return &contractError{code: "plugin.digest_mismatch", field: "digest", msg: "locked digest does not match bundle digest"}
	}
	return nil
}

// ApplyBundle inserts or replaces one plugin entry in the lock.
func ApplyBundle(l Lock, b Bundle, enabled bool) (Lock, error) {
	entry, err := LockFromBundle(b, enabled)
	if err != nil {
		return Lock{}, err
	}
	next := Lock{Schema: l.Schema, Plugins: append([]LockedPlugin(nil), l.Plugins...)}
	if next.Schema == "" {
		next.Schema = LockSchemaV1
	}
	for i, plugin := range next.Plugins {
		if plugin.Name != entry.Name {
			continue
		}
		if err := VerifyLockedDigest(plugin, b); err != nil {
			return Lock{}, err
		}
		next.Plugins[i] = entry
		return next, nil
	}
	next.Plugins = append(next.Plugins, entry)
	return next, nil
}

// Lookup returns the pinned entry for a plugin name.
func (l Lock) Lookup(name string) (LockedPlugin, bool) {
	for _, plugin := range l.Plugins {
		if plugin.Name == name {
			return plugin, true
		}
	}
	return LockedPlugin{}, false
}
