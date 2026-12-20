package sidestep

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/brachkow/sidestep/internal/trash"
)

// PluginID is the id herdr knows the auto-prune plugin by.
const PluginID = "sidestep.prune"

// workspace.closed hooks landed with the plugin event API; herdr refuses to link below this version.
const minHerdrVersion = "0.8.0"

// PluginDir holds the generated plugin manifest. The leading dot keeps it out of ListInstances.
func PluginDir() string { return filepath.Join(Home(), ".herdr-plugin") }

func herdrBin() string {
	if bin := os.Getenv("HERDR_BIN_PATH"); bin != "" {
		return bin
	}
	return "herdr"
}

// PluginManifest renders herdr-plugin.toml. A JSON array of strings is also a valid TOML array.
func PluginManifest(command []string, version string) string {
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(command)
	return fmt.Sprintf(`id = "%s"
name = "sidestep auto-prune"
version = "%s"
min_herdr_version = "%s"
description = "Move a sidestep instance to the Trash when its herdr workspace closes"
platforms = ["linux", "macos"]

[[events]]
on = "workspace.closed"
command = %s
`, PluginID, version, minHerdrVersion, strings.TrimSpace(encoded.String()))
}

// HookCommand is the command herdr runs on workspace.closed. Herdr runs it without a shell, so
// it needs an absolute path. entry should be the launcher path the user ran, not the file a
// symlink resolves to: a package manager swaps that file on upgrade, the launcher stays.
func HookCommand(entry string) []string {
	return []string{entry, "herdr", "prune"}
}

// LauncherPath returns the absolute path sidestep was started through, keeping symlinks.
func LauncherPath(arg0 string) (string, error) {
	if strings.ContainsRune(arg0, filepath.Separator) {
		return filepath.Abs(arg0)
	}
	found, err := exec.LookPath(arg0)
	if err != nil {
		return os.Executable()
	}
	return filepath.Abs(found)
}

func runHerdr(args ...string) error {
	var output bytes.Buffer
	command := exec.Command(herdrBin(), args...)
	command.Stdout = &output
	command.Stderr = &output
	if err := command.Run(); err != nil {
		detail := strings.TrimSpace(output.String())
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("herdr %s failed: %s", strings.Join(args[:2], " "), detail)
	}
	return nil
}

// InstallPlugin writes the manifest and links it into herdr, enabled.
func InstallPlugin(command []string, version string, log Logger) error {
	log = orDefault(log)
	dir := PluginDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "herdr-plugin.toml"), []byte(PluginManifest(command, version)), 0o644); err != nil {
		return err
	}
	if err := runHerdr("plugin", "link", dir, "--enabled"); err != nil {
		return err
	}
	log("Linked " + PluginID + " from " + dir)
	return nil
}

// UninstallPlugin unlinks the plugin and moves its directory to the Trash.
func UninstallPlugin(log Logger) error {
	log = orDefault(log)
	if err := runHerdr("plugin", "unlink", PluginID); err != nil {
		return err
	}
	if exists(PluginDir()) {
		_ = trash.Move(PluginDir())
	}
	log("Unlinked " + PluginID)
	return nil
}
