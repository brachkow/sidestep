package sidestep

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// LinksFile maps herdr workspace ids to instance names. It starts with a dot, so ListInstances
// never mistakes it for a project.
const LinksFile = ".herdr-workspaces.json"

func linksPath() string { return filepath.Join(Home(), LinksFile) }

func readLinks() map[string]string {
	contents, err := os.ReadFile(linksPath())
	if err != nil {
		return map[string]string{}
	}
	var raw map[string]any
	if err := json.Unmarshal(contents, &raw); err != nil {
		return map[string]string{}
	}
	links := map[string]string{}
	for workspaceID, name := range raw {
		if name, ok := name.(string); ok {
			links[workspaceID] = name
		}
	}
	return links
}

func writeLinks(links map[string]string) error {
	contents, err := json.MarshalIndent(links, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(Home(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(linksPath(), append(contents, '\n'), 0o644)
}

// LinkedInstanceName returns the instance a workspace was opened for.
func LinkedInstanceName(workspaceID string) (string, bool) {
	name, ok := readLinks()[workspaceID]
	return name, ok
}

// LinkWorkspace remembers the instance of a workspace. Entries whose instance is gone are dropped
// on every write, so the file cannot outgrow the home directory.
func LinkWorkspace(workspaceID, instanceName string) error {
	links := readLinks()
	links[workspaceID] = instanceName
	instances, err := ListInstances()
	if err != nil {
		return err
	}
	names := map[string]bool{}
	for _, instance := range instances {
		names[instance.Name] = true
	}
	for id, name := range links {
		if !names[name] {
			delete(links, id)
		}
	}
	return writeLinks(links)
}

// UnlinkWorkspace forgets a workspace.
func UnlinkWorkspace(workspaceID string) error {
	links := readLinks()
	if _, ok := links[workspaceID]; !ok {
		return nil
	}
	delete(links, workspaceID)
	return writeLinks(links)
}
