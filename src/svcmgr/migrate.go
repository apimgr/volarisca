package svcmgr

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/apimgr/volarisca/src/paths"
)

type serviceCommandRunner func(name string, args ...string) error

func migrateLegacySystemService(serviceType ServiceType) error {
	legacyName := paths.LegacyInternalName
	switch serviceType {
	case ServiceSystemd:
		return migrateLegacySystemdService(fmt.Sprintf("/etc/systemd/system/%s.service", legacyName), appName, runServiceCommand)
	case ServiceOpenRC:
		return migrateLegacyInitService(ServiceOpenRC, fmt.Sprintf("/etc/init.d/%s", legacyName), appName, runServiceCommand)
	case ServiceSysVinit:
		return migrateLegacyInitService(ServiceSysVinit, fmt.Sprintf("/etc/init.d/%s", legacyName), appName, runServiceCommand)
	case ServiceRunit:
		return migrateLegacyRunitService(runServiceCommand)
	case ServiceS6:
		return migrateLegacyS6Service(runServiceCommand)
	case ServiceLaunchd:
		return migrateLegacyLaunchdService(
			fmt.Sprintf("/Library/LaunchDaemons/io.github.%s.%s.plist", orgName, legacyName),
			fmt.Sprintf("/Library/LaunchDaemons/io.github.%s.%s.plist", orgName, appName),
			fmt.Sprintf("io.github.%s.%s", orgName, legacyName),
			fmt.Sprintf("io.github.%s.%s", orgName, appName),
			runServiceCommand,
		)
	case ServiceWindows:
		return migrateLegacyWindowsService(runServiceCommand)
	case ServiceBSDRC:
		return migrateLegacyBSDService(runServiceCommand)
	default:
		return nil
	}
}

func runServiceCommand(name string, args ...string) error {
	return exec.Command(name, args...).Run()
}

func readLegacyServiceFile(path string) ([]byte, bool, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("inspect legacy service file %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("legacy service file %q is not a regular file", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, fmt.Errorf("read legacy service file %q: %w", path, err)
	}
	if !strings.Contains(string(data), paths.LegacyInternalName) {
		return nil, false, fmt.Errorf("legacy service file %q does not identify the previous project", path)
	}
	return data, true, nil
}

func migrateLegacySystemdService(oldPath, newName string, run serviceCommandRunner) error {
	if run == nil {
		return fmt.Errorf("systemd migration requires a command runner")
	}
	if _, found, err := readLegacyServiceFile(oldPath); err != nil || !found {
		return err
	}
	oldName := paths.LegacyInternalName
	wasActive := run("systemctl", "is-active", "--quiet", oldName) == nil
	wasEnabled := run("systemctl", "is-enabled", "--quiet", oldName) == nil
	if wasActive {
		if err := run("systemctl", "stop", oldName); err != nil {
			return fmt.Errorf("stop legacy systemd service %q: %w", oldName, err)
		}
	}
	if wasEnabled {
		if err := run("systemctl", "disable", oldName); err != nil {
			if wasActive {
				_ = run("systemctl", "start", oldName)
			}
			return fmt.Errorf("disable legacy systemd service %q: %w", oldName, err)
		}
	}
	if wasActive {
		if err := run("systemctl", "start", newName); err != nil {
			_ = run("systemctl", "disable", newName)
			if wasEnabled {
				_ = run("systemctl", "enable", oldName)
			}
			_ = run("systemctl", "start", oldName)
			return fmt.Errorf("start renamed systemd service %q: %w", newName, err)
		}
	}
	if err := os.Remove(oldPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove legacy systemd service file %q: %w", oldPath, err)
	}
	if err := run("systemctl", "daemon-reload"); err != nil {
		return fmt.Errorf("reload systemd after service migration: %w", err)
	}
	return nil
}

func migrateLegacyLaunchdService(oldPath, newPath, oldLabel, newLabel string, run serviceCommandRunner) error {
	if run == nil {
		return fmt.Errorf("launchd migration requires a command runner")
	}
	if _, found, err := readLegacyServiceFile(oldPath); err != nil || !found {
		return err
	}
	wasLoaded := run("launchctl", "list", oldLabel) == nil
	if wasLoaded {
		if err := run("launchctl", "unload", oldPath); err != nil {
			return fmt.Errorf("unload legacy launchd service %q: %w", oldLabel, err)
		}
		if run("launchctl", "list", newLabel) != nil {
			if err := run("launchctl", "load", newPath); err != nil {
				_ = run("launchctl", "load", oldPath)
				return fmt.Errorf("load renamed launchd service from %q: %w", newPath, err)
			}
		}
	}
	if err := os.Remove(oldPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove legacy launchd plist %q: %w", oldPath, err)
	}
	return nil
}

func migrateLegacyUserSystemdService() error {
	currentPath, err := userServiceFilePath()
	if err != nil {
		return err
	}
	oldPath := filepath.Join(filepath.Dir(currentPath), paths.LegacyInternalName+".service")
	userRunner := func(name string, args ...string) error {
		if name != "systemctl" {
			return runServiceCommand(name, args...)
		}
		return runServiceCommand(name, append([]string{"--user"}, args...)...)
	}
	return migrateLegacySystemdService(oldPath, appName+".service", userRunner)
}

func migrateLegacyUserLaunchdService() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve user home directory: %w", err)
	}
	launchAgentsDir := filepath.Join(homeDir, "Library", "LaunchAgents")
	oldLabel := fmt.Sprintf("io.github.%s.%s", orgName, paths.LegacyInternalName)
	newLabel := fmt.Sprintf("io.github.%s.%s", orgName, appName)
	return migrateLegacyLaunchdService(
		filepath.Join(launchAgentsDir, oldLabel+".plist"),
		filepath.Join(launchAgentsDir, newLabel+".plist"),
		oldLabel,
		newLabel,
		runServiceCommand,
	)
}

func migrateLegacyUserTaskSchedulerTask(run serviceCommandRunner) error {
	oldName := paths.LegacyInternalName
	if err := run("schtasks.exe", "/Query", "/TN", oldName); err != nil {
		return nil
	}
	_ = run("schtasks.exe", "/End", "/TN", oldName)
	if err := run("schtasks.exe", "/Delete", "/TN", oldName, "/F"); err != nil {
		return fmt.Errorf("remove legacy user logon task %q: %w", oldName, err)
	}
	return nil
}

func migrateLegacyInitService(serviceType ServiceType, oldPath, newName string, run serviceCommandRunner) error {
	content, found, err := readLegacyServiceFile(oldPath)
	if err != nil || !found {
		return err
	}
	oldName := paths.LegacyInternalName
	statusCommand := "service"
	if serviceType == ServiceOpenRC {
		statusCommand = "rc-service"
	}
	wasActive := run(statusCommand, oldName, "status") == nil
	if wasActive {
		if err := run(statusCommand, oldName, "stop"); err != nil {
			return fmt.Errorf("stop legacy service %q: %w", oldName, err)
		}
	}
	if serviceType == ServiceOpenRC {
		if err := run("rc-update", "del", oldName, "default"); err != nil {
			if wasActive {
				_ = run(statusCommand, oldName, "start")
			}
			return fmt.Errorf("disable legacy OpenRC service %q: %w", oldName, err)
		}
	} else if err := run("update-rc.d", "-f", oldName, "remove"); err != nil {
		if fallbackErr := run("chkconfig", oldName, "off"); fallbackErr != nil {
			if wasActive {
				_ = run(statusCommand, oldName, "start")
			}
			return fmt.Errorf("disable legacy SysV service %q: %w", oldName, err)
		}
		_ = run("chkconfig", "--del", oldName)
	}
	if wasActive {
		if err := run(statusCommand, newName, "start"); err != nil {
			if err := os.WriteFile(oldPath, content, 0o755); err == nil {
				if serviceType == ServiceOpenRC {
					_ = run("rc-update", "add", oldName, "default")
				} else {
					_ = run("update-rc.d", oldName, "defaults")
				}
				_ = run(statusCommand, oldName, "start")
			}
			return fmt.Errorf("start renamed service %q: %w", newName, err)
		}
	}
	if err := os.Remove(oldPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove legacy init script %q: %w", oldPath, err)
	}
	return nil
}

func migrateLegacyRunitService(run serviceCommandRunner) error {
	oldName := paths.LegacyInternalName
	oldDir := filepath.Join("/etc/sv", oldName)
	_, found, err := readLegacyServiceFile(filepath.Join(oldDir, "run"))
	if err != nil || !found {
		return err
	}
	linkPath := filepath.Join("/var/service", oldName)
	linkInfo, err := os.Lstat(linkPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect legacy runit link %q: %w", linkPath, err)
	}
	if err == nil && linkInfo.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("legacy runit path %q is not a symlink", linkPath)
	}
	wasActive := run("sv", "status", oldName) == nil
	if wasActive {
		if err := run("sv", "down", oldName); err != nil {
			return fmt.Errorf("stop legacy runit service %q: %w", oldName, err)
		}
	}
	if err := os.Remove(linkPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove legacy runit link %q: %w", linkPath, err)
	}
	if err := os.RemoveAll(oldDir); err != nil {
		return fmt.Errorf("remove legacy runit service directory %q: %w", oldDir, err)
	}
	return nil
}

func migrateLegacyS6Service(run serviceCommandRunner) error {
	oldName := paths.LegacyInternalName
	oldDir := filepath.Join("/etc/s6/sv", oldName)
	scanDir := s6ScanDirectory()
	if scanDir == "" {
		scanDir = "/run/service"
	}
	return migrateLegacyS6ServiceAt(oldDir, scanDir, run)
}

func migrateLegacyS6ServiceAt(oldDir, scanDir string, run serviceCommandRunner) error {
	_, found, err := readLegacyServiceFile(filepath.Join(oldDir, "run"))
	if err != nil || !found {
		return err
	}
	oldName := paths.LegacyInternalName
	linkPath := filepath.Join(scanDir, oldName)
	linkInfo, err := os.Lstat(linkPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect legacy s6 link %q: %w", linkPath, err)
	}
	if err == nil && linkInfo.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("legacy s6 path %q is not a symlink", linkPath)
	}
	if err == nil {
		if err := run("s6-svc", "-d", linkPath); err != nil {
			return fmt.Errorf("stop legacy s6 service %q: %w", oldName, err)
		}
	}
	if err := os.Remove(linkPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove legacy s6 link %q: %w", linkPath, err)
	}
	if err := run("s6-svscanctl", "-a", scanDir); err != nil {
		return fmt.Errorf("reload s6 after legacy service removal: %w", err)
	}
	if err := os.RemoveAll(oldDir); err != nil {
		return fmt.Errorf("remove legacy s6 service directory %q: %w", oldDir, err)
	}
	return nil
}

func migrateLegacyBSDService(run serviceCommandRunner) error {
	oldName := paths.LegacyInternalName
	oldPath := filepath.Join("/usr/local/etc/rc.d", oldName)
	content, found, err := readLegacyServiceFile(oldPath)
	if err != nil || !found {
		return err
	}
	wasActive := run("service", oldName, "status") == nil
	if wasActive {
		if err := run("service", oldName, "stop"); err != nil {
			return fmt.Errorf("stop legacy BSD service %q: %w", oldName, err)
		}
	}
	if err := run("sysrc", "-x", oldName+"_enable"); err != nil {
		if err := run("rcctl", "disable", oldName); err != nil {
			if wasActive {
				_ = run("service", oldName, "start")
			}
			return fmt.Errorf("disable legacy BSD service %q: %w", oldName, err)
		}
	}
	if wasActive {
		if err := run("service", appName, "start"); err != nil {
			if err := os.WriteFile(oldPath, content, 0o755); err == nil {
				_ = run("sysrc", oldName+"_enable=YES")
				_ = run("service", oldName, "start")
			}
			return fmt.Errorf("start renamed BSD service %q: %w", appName, err)
		}
	}
	if err := os.Remove(oldPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove legacy BSD service file %q: %w", oldPath, err)
	}
	return nil
}

func migrateLegacyWindowsService(run serviceCommandRunner) error {
	oldName := paths.LegacyInternalName
	query, err := exec.Command("sc.exe", "qc", oldName).CombinedOutput()
	if err != nil {
		return nil
	}
	queryText := strings.ToLower(string(query))
	if !strings.Contains(queryText, "binary_path_name") || !strings.Contains(queryText, strings.ToLower(oldName)) {
		return fmt.Errorf("legacy Windows service %q has an unrecognized definition", oldName)
	}
	status, _ := exec.Command("sc.exe", "query", oldName).CombinedOutput()
	wasActive := strings.Contains(strings.ToUpper(string(status)), "RUNNING")
	if wasActive {
		if err := run("sc.exe", "stop", oldName); err != nil {
			return fmt.Errorf("stop legacy Windows service %q: %w", oldName, err)
		}
	}
	if err := run("sc.exe", "delete", oldName); err != nil {
		return fmt.Errorf("delete legacy Windows service %q: %w", oldName, err)
	}
	if wasActive {
		if err := run("sc.exe", "start", appName); err != nil {
			return fmt.Errorf("start renamed Windows service %q: %w", appName, err)
		}
	}
	return nil
}
