package sidestep

import (
	"path/filepath"
	"testing"
)

func TestClosedWorkspaceID(t *testing.T) {
	cases := map[string]string{
		`{"workspace_id":"w1"}`:                                                "w1",
		`{"type":"workspace_closed","workspace_id":"w2"}`:                      "w2",
		`{"event":"x","data":{"type":"workspace_closed","workspace_id":"w3"}}`: "w3",
	}
	for payload, expected := range cases {
		if got, ok := ClosedWorkspaceID(payload); !ok || got != expected {
			t.Errorf("ClosedWorkspaceID(%s) = %q, %v", payload, got, ok)
		}
	}
	for _, payload := range []string{`{"type":"workspace_opened","workspace_id":"w1"}`, `not json`, `null`, ``, `{"workspace_id":7}`} {
		if got, ok := ClosedWorkspaceID(payload); ok {
			t.Errorf("ClosedWorkspaceID(%s) = %q", payload, got)
		}
	}
}

func linkedInstance(t *testing.T) (string, Instance) {
	t.Helper()
	home := useHome(t)
	instance := gitInstance(t, home, "app/calm-fox")
	if err := LinkWorkspace("w1", instance.Name); err != nil {
		t.Fatal(err)
	}
	return home, instance
}

func TestPruneClosedWorkspaceTrashesTheLinkedInstance(t *testing.T) {
	_, instance := linkedInstance(t)
	calls := fakeTrash(t)

	result, err := PruneClosedWorkspace(`{"workspace_id":"w1"}`)

	if err != nil || result.Outcome != PruneRemoved || result.Instance.Name != instance.Name {
		t.Fatalf("result %+v, err %v", result, err)
	}
	if len(*calls) != 1 {
		t.Errorf("trashed %v", trashed(calls))
	}
	if _, ok := LinkedInstanceName("w1"); ok {
		t.Error("link kept")
	}
}

func TestPruneClosedWorkspaceKeepsADirtyInstanceButForgetsTheLink(t *testing.T) {
	_, instance := linkedInstance(t)
	calls := fakeTrash(t)
	writeFile(t, filepath.Join(instance.Path, "new.txt"), "")

	result, _ := PruneClosedWorkspace(`{"workspace_id":"w1"}`)

	if result.Outcome != PruneDirty || len(*calls) != 0 {
		t.Errorf("result %+v", result)
	}
	if _, ok := LinkedInstanceName("w1"); ok {
		t.Error("link kept")
	}
}

func TestPruneClosedWorkspaceIgnoresUnlinkedAndUnreadableEvents(t *testing.T) {
	linkedInstance(t)
	calls := fakeTrash(t)

	for _, payload := range []string{`{"workspace_id":"other"}`, `garbage`} {
		if result, _ := PruneClosedWorkspace(payload); result.Outcome != PruneUnlinked {
			t.Errorf("%s: %+v", payload, result)
		}
	}
	if len(*calls) != 0 {
		t.Errorf("trashed %v", trashed(calls))
	}
}
