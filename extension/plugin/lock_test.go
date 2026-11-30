package plugin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLockFromBundle(t *testing.T) {
	b := validBundle()
	entry, err := LockFromBundle(b, true)
	if err != nil {
		t.Fatalf("LockFromBundle() error = %v", err)
	}
	if entry.Name != b.Name || entry.Version != b.Version || entry.Digest != b.Digest || !entry.Enabled {
		t.Fatalf("entry mismatch: %+v", entry)
	}
}

func TestLockFromBundleRejectsInvalidBundle(t *testing.T) {
	b := validBundle()
	b.Digest = "md5:abc"
	if _, err := LockFromBundle(b, true); ErrorCode(err) != ReasonInvalidField {
		t.Fatalf("code = %q", ErrorCode(err))
	}
}

func TestApplyBundleInsertAndReplace(t *testing.T) {
	b := validBundle()
	lock, err := ApplyBundle(Lock{}, b, true)
	if err != nil {
		t.Fatalf("ApplyBundle() error = %v", err)
	}
	if lock.Schema != LockSchemaV1 || len(lock.Plugins) != 1 || !lock.Plugins[0].Enabled {
		t.Fatalf("inserted lock = %+v", lock)
	}

	lock, err = ApplyBundle(lock, b, false)
	if err != nil {
		t.Fatalf("ApplyBundle() replace error = %v", err)
	}
	if len(lock.Plugins) != 1 || lock.Plugins[0].Enabled {
		t.Fatalf("replaced lock = %+v", lock)
	}

	other := validBundle()
	other.Name = "other"
	lock, err = ApplyBundle(lock, other, true)
	if err != nil {
		t.Fatalf("ApplyBundle() second insert error = %v", err)
	}
	if len(lock.Plugins) != 2 {
		t.Fatalf("plugin count = %d", len(lock.Plugins))
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin.lock.json")
	lock := Lock{Schema: LockSchemaV1, Plugins: []LockedPlugin{
		{Name: "beta", Version: "1.0.0", Compat: ">=1.0.0 <2.0.0", Digest: "sha256:bb", Source: "bundle", Enabled: true},
		{Name: "alpha", Version: "1.0.0", Compat: ">=1.0.0 <2.0.0", Digest: "sha256:aa", Source: "bundle", Enabled: false},
	}}
	if err := lock.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	loaded, err := LoadLock(path)
	if err != nil {
		t.Fatalf("LoadLock() error = %v", err)
	}
	if loaded.Schema != LockSchemaV1 || len(loaded.Plugins) != 2 {
		t.Fatalf("loaded lock = %+v", loaded)
	}
	if loaded.Plugins[0].Name != "alpha" || loaded.Plugins[1].Name != "beta" {
		t.Fatalf("plugins not sorted: %+v", loaded.Plugins)
	}
}

func TestSaveIsDeterministic(t *testing.T) {
	dir := t.TempDir()
	lock := Lock{Schema: LockSchemaV1, Plugins: []LockedPlugin{
		{Name: "zeta", Digest: "sha256:zz"},
		{Name: "alpha", Digest: "sha256:aa"},
	}}
	first := filepath.Join(dir, "first.json")
	second := filepath.Join(dir, "second.json")
	if err := lock.Save(first); err != nil {
		t.Fatalf("Save(first) error = %v", err)
	}
	if err := lock.Save(second); err != nil {
		t.Fatalf("Save(second) error = %v", err)
	}
	firstBytes, err := os.ReadFile(first)
	if err != nil {
		t.Fatalf("ReadFile(first) error = %v", err)
	}
	secondBytes, err := os.ReadFile(second)
	if err != nil {
		t.Fatalf("ReadFile(second) error = %v", err)
	}
	if string(firstBytes) != string(secondBytes) {
		t.Fatalf("lock output is not deterministic")
	}
}

func TestLockValidateSchema(t *testing.T) {
	err := Lock{Schema: "plugin.lock.v2"}.Validate()
	if ErrorCode(err) != ReasonInvalidField || ErrorField(err) != "schema" {
		t.Fatalf("code = %q field = %q", ErrorCode(err), ErrorField(err))
	}
}

func TestLockValidateDuplicates(t *testing.T) {
	lock := Lock{Schema: LockSchemaV1, Plugins: []LockedPlugin{
		{Name: "demo", Digest: "sha256:aa"},
		{Name: "demo", Digest: "sha256:bb"},
	}}
	if err := lock.Validate(); ErrorCode(err) != ReasonDuplicateContribution {
		t.Fatalf("code = %q", ErrorCode(err))
	}
}

func TestLoadLockRejectsBadSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin.lock.json")
	if err := os.WriteFile(path, []byte(`{"schema":"plugin.lock.v2","plugins":[]}`), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if _, err := LoadLock(path); ErrorCode(err) != ReasonInvalidField {
		t.Fatalf("code = %q", ErrorCode(err))
	}
}

func TestLoadLockMissingFile(t *testing.T) {
	lock, err := LoadLock(filepath.Join(t.TempDir(), "absent.json"))
	if err != nil {
		t.Fatalf("LoadLock() error = %v", err)
	}
	if lock.Schema != LockSchemaV1 || len(lock.Plugins) != 0 {
		t.Fatalf("lock = %+v", lock)
	}
}

func TestVerifyLockedDigestMismatch(t *testing.T) {
	b := validBundle()
	locked := LockedPlugin{Name: b.Name, Digest: "sha256:deadbeef"}
	err := VerifyLockedDigest(locked, b)
	if ErrorCode(err) != "plugin.digest_mismatch" || ErrorField(err) != "digest" {
		t.Fatalf("code = %q field = %q", ErrorCode(err), ErrorField(err))
	}
}

func TestApplyBundleDigestMismatch(t *testing.T) {
	b := validBundle()
	lock := Lock{Schema: LockSchemaV1, Plugins: []LockedPlugin{
		{Name: b.Name, Digest: "sha256:deadbeef"},
	}}
	if _, err := ApplyBundle(lock, b, true); ErrorCode(err) != "plugin.digest_mismatch" {
		t.Fatalf("code = %q", ErrorCode(err))
	}
}

func TestSaveInvalidDoesNotCreateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plugin.lock.json")
	if err := (Lock{}).Save(path); err == nil {
		t.Fatalf("Save() expected error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("target file should not exist, stat error = %v", err)
	}
}

func TestLookup(t *testing.T) {
	lock := Lock{Schema: LockSchemaV1, Plugins: []LockedPlugin{
		{Name: "demo", Version: "1.0.0", Digest: "sha256:aa"},
	}}
	entry, ok := lock.Lookup("demo")
	if !ok || entry.Version != "1.0.0" {
		t.Fatalf("Lookup(demo) = %+v, %v", entry, ok)
	}
	if _, ok := lock.Lookup("absent"); ok {
		t.Fatalf("Lookup(absent) should miss")
	}
}

func TestSaveMatchesSortedContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plugin.lock.json")
	lock := Lock{Schema: LockSchemaV1, Plugins: []LockedPlugin{
		{Name: "zeta", Digest: "sha256:zz"},
		{Name: "alpha", Digest: "sha256:aa"},
	}}
	if err := lock.Save(path); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	text := string(data)
	if strings.Index(text, `"alpha"`) > strings.Index(text, `"zeta"`) {
		t.Fatalf("lock content not sorted: %s", text)
	}
}
