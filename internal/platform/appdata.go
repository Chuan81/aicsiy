package platform

import (
	"os"
	"path/filepath"
)

// AppDataDirInfo returns both the persistent user data directory and whether portable mode is active
// in a single pass (avoiding redundant os.Executable / os.UserConfigDir / os.Stat syscalls at startup).
func AppDataDirInfo() (string, bool) {
	exeDir := ""
	if exe, err := os.Executable(); err == nil && exe != "" {
		exeDir = filepath.Dir(exe)
	}
	userCfg, _ := os.UserConfigDir()
	return resolveAppDataDir(exeDir, userCfg)
}

// AppDataDir returns the directory used for persistent user data (settings.json, logs/, wallpaper.png).
// When a "portable.txt" marker or an existing "settings.json" sits beside the executable, aicsiy runs in
// true portable mode and keeps all data alongside the binary instead of writing to %APPDATA%.
func AppDataDir() string {
	dir, _ := AppDataDirInfo()
	return dir
}

// IsPortableMode reports whether aicsiy is currently running in portable mode (portable.txt or
// settings.json located next to the executable).
func IsPortableMode() bool {
	_, portable := AppDataDirInfo()
	return portable
}

func resolveAppDataDir(exeDir, userConfigDir string) (string, bool) {
	if exeDir != "" {
		if isRegularFile(filepath.Join(exeDir, "portable.txt")) || isRegularFile(filepath.Join(exeDir, "settings.json")) {
			return exeDir, true
		}
	}
	if userConfigDir != "" {
		return filepath.Join(userConfigDir, "aicsiy"), false
	}
	return filepath.Join(os.TempDir(), "aicsiy"), false
}

func isRegularFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir()
}
