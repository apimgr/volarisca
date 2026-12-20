package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

const legacyProjectName = LegacyInternalName

// MigrateLegacyProjectDirs moves default runtime directories to the renamed
// internal name while leaving operator-configured paths untouched.
func MigrateLegacyProjectDirs(configDir, dataDir, logsDir, cacheDir, backupDir, pidFile string) error {
	newConfig, newData, newLogs := GetDefaultDirs(defaultProjectName)
	oldConfig, oldData, oldLogs := GetDefaultDirs(legacyProjectName)
	pairs := []legacyDirectoryPair{
		{old: oldConfig, new: newConfig, requested: configDir},
		{old: oldData, new: newData, requested: dataDir},
		{old: oldLogs, new: newLogs, requested: logsDir},
		{old: GetCacheDir(legacyProjectName), new: GetCacheDir(defaultProjectName), requested: cacheDir},
		{old: filepath.Dir(GetPIDFile(legacyProjectName)), new: filepath.Dir(GetPIDFile(defaultProjectName)), requested: filepath.Dir(pidFile)},
	}
	if os.Getenv("BACKUP_DIR") == "" {
		newDefaultBackup := GetBackupDir("", newData)
		oldDefaultBackup := filepath.Join(filepath.Dir(newDefaultBackup), legacyProjectName)
		if relative, err := filepath.Rel(newData, newDefaultBackup); err == nil && relative != ".." && !filepath.IsAbs(relative) && !startsWithParent(relative) {
			oldDefaultBackup = filepath.Join(oldData, relative)
		}
		pairs = append(pairs, legacyDirectoryPair{
			old: oldDefaultBackup, new: newDefaultBackup, requested: backupDir,
		})
	}
	return migrateLegacyDirectories(pairs)
}

func migrateLegacyDirectories(pairs []legacyDirectoryPair) error {
	for _, pair := range pairs {
		if filepath.Clean(pair.requested) != filepath.Clean(pair.new) || filepath.Clean(pair.old) == filepath.Clean(pair.new) {
			continue
		}
		if err := validateLegacyDirectoryPair(pair.old, pair.new); err != nil {
			return err
		}
	}
	for _, pair := range pairs {
		if filepath.Clean(pair.requested) != filepath.Clean(pair.new) || filepath.Clean(pair.old) == filepath.Clean(pair.new) {
			continue
		}
		if err := migrateLegacyDirectory(pair.old, pair.new); err != nil {
			return err
		}
	}
	return nil
}

func startsWithParent(path string) bool {
	return path == ".." || len(path) > 3 && path[:3] == ".."+string(filepath.Separator)
}

type legacyDirectoryPair struct {
	old       string
	new       string
	requested string
}

func validateLegacyDirectoryPair(oldPath, newPath string) error {
	oldInfo, err := os.Lstat(oldPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect legacy project directory %q: %w", oldPath, err)
	}
	if !oldInfo.IsDir() || oldInfo.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("legacy project path %q is not a real directory", oldPath)
	}
	if _, err := os.Lstat(newPath); err == nil {
		return fmt.Errorf("cannot migrate %q: destination %q already exists", oldPath, newPath)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("inspect new project directory %q: %w", newPath, err)
	}
	return nil
}

func migrateLegacyDirectory(oldPath, newPath string) error {
	if err := validateLegacyDirectoryPair(oldPath, newPath); err != nil {
		return err
	}
	if _, err := os.Lstat(oldPath); os.IsNotExist(err) {
		return nil
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		return fmt.Errorf("migrate project directory %q to %q: %w", oldPath, newPath, err)
	}
	return nil
}
