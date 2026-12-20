package sidestep

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestLinkWorkspaceRemembersTheInstance(t *testing.T) {
	home := useHome(t)
	makeInstance(t, home, "app/calm-fox")

	if err := LinkWorkspace("w1", "app/calm-fox"); err != nil {
		t.Fatal(err)
	}

	if name, ok := LinkedInstanceName("w1"); !ok || name != "app/calm-fox" {
		t.Errorf("got %q, %v", name, ok)
	}
}

func TestLinkWorkspaceKeepsOtherLinks(t *testing.T) {
	home := useHome(t)
	makeInstance(t, home, "app/calm-fox")
	makeInstance(t, home, "app/brave-owl")
	_ = LinkWorkspace("w1", "app/calm-fox")

	_ = LinkWorkspace("w2", "app/brave-owl")

	if name, _ := LinkedInstanceName("w1"); name != "app/calm-fox" {
		t.Errorf("w1 now %q", name)
	}
}

func TestLinkWorkspaceDropsLinksWhoseInstanceIsGone(t *testing.T) {
	home := useHome(t)
	writeFile(t, filepath.Join(home, LinksFile), `{"old": "app/gone"}`)
	makeInstance(t, home, "app/calm-fox")

	_ = LinkWorkspace("w1", "app/calm-fox")

	if _, ok := LinkedInstanceName("old"); ok {
		t.Error("stale link kept")
	}
}

func TestLinksFileIsNotAnInstance(t *testing.T) {
	home := useHome(t)
	makeInstance(t, home, "app/calm-fox")
	_ = LinkWorkspace("w1", "app/calm-fox")

	if names := instanceNames(t); !slices.Equal(names, []string{"app/calm-fox"}) {
		t.Errorf("got %v", names)
	}
}

func TestLinkedInstanceNameIgnoresUnknownAndCorruptedLinks(t *testing.T) {
	home := useHome(t)
	if _, ok := LinkedInstanceName("w1"); ok {
		t.Error("found a link without a file")
	}
	writeFile(t, filepath.Join(home, LinksFile), "{not json")
	if _, ok := LinkedInstanceName("w1"); ok {
		t.Error("found a link in a corrupted file")
	}
}

func TestUnlinkWorkspaceForgetsIt(t *testing.T) {
	home := useHome(t)
	makeInstance(t, home, "app/calm-fox")
	_ = LinkWorkspace("w1", "app/calm-fox")

	if err := UnlinkWorkspace("w1"); err != nil {
		t.Fatal(err)
	}
	if err := UnlinkWorkspace("unknown"); err != nil {
		t.Fatal(err)
	}

	if _, ok := LinkedInstanceName("w1"); ok {
		t.Error("link kept")
	}
}
