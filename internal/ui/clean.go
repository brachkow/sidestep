package ui

import (
	"errors"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/huh/v2"
	"github.com/brachkow/sidestep/internal/sidestep"
)

// CleanCandidate is an instance offered for removal.
type CleanCandidate struct {
	Instance sidestep.Instance
	Dirty    bool
}

func candidateLabel(candidate CleanCandidate) string {
	parts := []string{candidate.Instance.Name, dimStyle.Render(candidate.Instance.CreatedAt.Format(dateLayout))}
	if candidate.Dirty {
		parts = append(parts, warningStyle.Render("uncommitted changes"))
	}
	return strings.Join(parts, " ")
}

// NewCleanForm builds the checklist. Clean instances start checked; dirty ones only with
// preselectDirty. The chosen indexes land in selected when the form completes.
func NewCleanForm(candidates []CleanCandidate, preselectDirty bool, selected *[]int) *huh.Form {
	options := make([]huh.Option[int], 0, len(candidates))
	for index, candidate := range candidates {
		options = append(options, huh.NewOption(candidateLabel(candidate), index).Selected(preselectDirty || !candidate.Dirty))
	}
	// huh sizes the list by its options and then takes the title's line out of that, which hides
	// the last option, so the height counts the title explicitly.
	field := huh.NewMultiSelect[int]().
		Title("Select instances to move to Trash").
		Options(options...).
		Value(selected).
		Filterable(false).
		Height(len(options) + 1)
	keymap := huh.NewDefaultKeyMap()
	keymap.Quit = key.NewBinding(key.WithKeys("ctrl+c", "esc", "q"))
	keymap.MultiSelect.Submit = key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "move to Trash"))
	keymap.MultiSelect.SelectAll = key.NewBinding(key.WithKeys("ctrl+a", "a"), key.WithHelp("a", "select all"))
	keymap.MultiSelect.SelectNone = key.NewBinding(key.WithKeys("ctrl+a", "a"), key.WithHelp("a", "select none"), key.WithDisabled())
	return huh.NewForm(huh.NewGroup(field)).WithKeyMap(keymap).WithShowHelp(true)
}

// PickCandidates returns the candidates at the selected indexes, in list order.
func PickCandidates(candidates []CleanCandidate, selected []int) []CleanCandidate {
	chosen := map[int]bool{}
	for _, index := range selected {
		chosen[index] = true
	}
	picked := []CleanCandidate{}
	for index, candidate := range candidates {
		if chosen[index] {
			picked = append(picked, candidate)
		}
	}
	return picked
}

// SelectInstancesToClean shows the checklist. ok is false when the user cancelled.
func SelectInstancesToClean(candidates []CleanCandidate, preselectDirty bool) (picked []CleanCandidate, ok bool, err error) {
	var selected []int
	err = NewCleanForm(candidates, preselectDirty, &selected).Run()
	if errors.Is(err, huh.ErrUserAborted) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return PickCandidates(candidates, selected), true, nil
}
