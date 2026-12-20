package paths

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrateLegacyDirectoriesMovesDefaultDirectory(t *testing.T) {
	root := newScratchDir(t)
	oldPath := filepath.Join(root, legacyProjectName)
	newPath := filepath.Join(root, defaultProjectName)
	if err := os.Mkdir(oldPath, 0o700); err != nil {
		t.Fatal(err)
	}
	want := []byte("existing config")
	if err := os.WriteFile(filepath.Join(oldPath, "server.yml"), want, 0o600); err != nil {
		t.Fatal(err)
	}

	err := migrateLegacyDirectories([]legacyDirectoryPair{{old: oldPath, new: newPath, requested: newPath}})
	if err != nil {
		t.Fatalf("migrateLegacyDirectories: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(newPath, "server.yml"))
	if err != nil {
		t.Fatalf("read migrated file: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("migrated file = %q, want %q", got, want)
	}
	if _, err := os.Lstat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("legacy directory still exists: %v", err)
	}
}

func TestMigrateLegacyDirectoriesRejectsConflictWithoutMoving(t *testing.T) {
	root := newScratchDir(t)
	oldPath := filepath.Join(root, legacyProjectName)
	newPath := filepath.Join(root, defaultProjectName)
	for _, path := range []string{oldPath, newPath} {
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	err := migrateLegacyDirectories([]legacyDirectoryPair{{old: oldPath, new: newPath, requested: newPath}})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("migrateLegacyDirectories error = %v, want destination conflict", err)
	}
	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("legacy directory was moved despite conflict: %v", err)
	}
}

func TestMigrateLegacyDirectoriesIgnoresExplicitOverride(t *testing.T) {
	root := newScratchDir(t)
	oldPath := filepath.Join(root, legacyProjectName)
	newPath := filepath.Join(root, defaultProjectName)
	override := filepath.Join(root, "operator-config")
	if err := os.Mkdir(oldPath, 0o700); err != nil {
		t.Fatal(err)
	}
	err := migrateLegacyDirectories([]legacyDirectoryPair{{old: oldPath, new: newPath, requested: override}})
	if err != nil {
		t.Fatalf("migrateLegacyDirectories: %v", err)
	}
	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("legacy directory moved for an explicit override: %v", err)
	}
}

func TestMigrateLegacyDirectoriesRejectsSymlink(t *testing.T) {
	root := newScratchDir(t)
	target := filepath.Join(root, "target")
	oldPath := filepath.Join(root, legacyProjectName)
	newPath := filepath.Join(root, defaultProjectName)
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, oldPath); err != nil {
		t.Fatal(err)
	}
	err := migrateLegacyDirectories([]legacyDirectoryPair{{old: oldPath, new: newPath, requested: newPath}})
	if err == nil || !strings.Contains(err.Error(), "not a real directory") {
		t.Fatalf("migrateLegacyDirectories error = %v, want symlink rejection", err)
	}
}
