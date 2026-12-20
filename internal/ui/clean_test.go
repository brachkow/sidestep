package ui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/charmbracelet/x/ansi"
)

func cleanCandidates() []CleanCandidate {
	instances := fakeInstances(3)
	return []CleanCandidate{
		{Instance: instances[0]},
		{Instance: instances[1], Dirty: true},
		{Instance: instances[2]},
	}
}

// runForm feeds key presses to a huh form, running the commands each returns.
func runForm(form *huh.Form, messages ...tea.Msg) *huh.Form {
	apply := func(msg tea.Msg) tea.Cmd {
		model, cmd := form.Update(msg)
		form = model.(*huh.Form)
		return cmd
	}
	var flush func(cmd tea.Cmd, depth int)
	flush = func(cmd tea.Cmd, depth int) {
		if cmd == nil || depth > 5 {
			return
		}
		msg := cmd()
		if batch, ok := msg.(tea.BatchMsg); ok {
			for _, inner := range batch {
				flush(inner, depth+1)
			}
			return
		}
		if _, ok := msg.(tea.QuitMsg); ok || msg == nil {
			return
		}
		flush(apply(msg), depth+1)
	}
	flush(form.Init(), 0)
	for _, msg := range messages {
		flush(apply(msg), 0)
	}
	return form
}

func formView(form *huh.Form) string { return ansi.Strip(form.View()) }

func submitted(t *testing.T, candidates []CleanCandidate, preselectDirty bool, keys ...string) ([]CleanCandidate, *huh.Form) {
	t.Helper()
	var selected []int
	form := runForm(NewCleanForm(candidates, preselectDirty, &selected), press(append(keys, "enter")...)...)
	return PickCandidates(candidates, selected), form
}

func names(candidates []CleanCandidate) []string {
	result := []string{}
	for _, candidate := range candidates {
		result = append(result, candidate.Instance.Name)
	}
	return result
}

func TestCleanFormChecksCleanInstancesOnly(t *testing.T) {
	candidates := cleanCandidates()

	picked, form := submitted(t, candidates, false)

	if form.State != huh.StateCompleted {
		t.Fatalf("state %v", form.State)
	}
	if !slices.Equal(names(picked), names([]CleanCandidate{candidates[0], candidates[2]})) {
		t.Errorf("picked %v", names(picked))
	}
}

func TestCleanFormMarksDirtyInstances(t *testing.T) {
	var selected []int
	form := runForm(NewCleanForm(cleanCandidates(), false, &selected))

	view := formView(form)

	if strings.Count(view, "app/") != 3 {
		t.Errorf("not every instance is visible:\n%s", view)
	}
	if strings.Count(view, "uncommitted changes") != 1 {
		t.Errorf("view:\n%s", view)
	}
	if !strings.Contains(view, "Select instances to move to Trash") || !strings.Contains(view, "enter move to Trash") {
		t.Errorf("view:\n%s", view)
	}
}

func TestCleanFormPreselectsDirtyInstancesWhenAsked(t *testing.T) {
	candidates := cleanCandidates()

	picked, _ := submitted(t, candidates, true)

	if len(picked) != 3 {
		t.Errorf("picked %v", names(picked))
	}
}

func TestCleanFormTogglesTheHighlightedInstance(t *testing.T) {
	candidates := cleanCandidates()

	picked, _ := submitted(t, candidates, false, " ", "down", " ")

	if !slices.Equal(names(picked), names(candidates[1:])) {
		t.Errorf("picked %v", names(picked))
	}
}

func TestCleanFormTogglesEverythingWithA(t *testing.T) {
	candidates := cleanCandidates()

	all, _ := submitted(t, candidates, false, "a")
	none, _ := submitted(t, candidates, false, "a", "a")

	if len(all) != 3 || len(none) != 0 {
		t.Errorf("all %v, none %v", names(all), names(none))
	}
}

func TestCleanFormCancelsOnEscapeAndQ(t *testing.T) {
	for _, key := range []string{"esc", "q"} {
		var selected []int
		form := runForm(NewCleanForm(cleanCandidates(), false, &selected), press(key)...)

		if form.State != huh.StateAborted {
			t.Errorf("%s: state %v", key, form.State)
		}
	}
}
