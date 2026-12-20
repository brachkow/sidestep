package ui

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/brachkow/sidestep/internal/sidestep"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/charmbracelet/x/ansi"
)

func fakeInstances(count int) []sidestep.Instance {
	instances := make([]sidestep.Instance, 0, count)
	for range count {
		name := "app/" + gofakeit.Adjective() + "-" + gofakeit.Animal()
		instances = append(instances, sidestep.Instance{
			Name:      strings.ToLower(name),
			Path:      filepath.Join("/home/.sidestep", strings.ToLower(name)),
			CreatedAt: gofakeit.PastDate(),
		})
	}
	return instances
}

type removeCall struct {
	name  string
	force bool
}

func fakeRemove(outcomes ...sidestep.RemoveOutcome) (RemoveFunc, *[]removeCall) {
	calls := &[]removeCall{}
	return func(instance sidestep.Instance, force bool) (sidestep.RemoveOutcome, error) {
		outcome := outcomes[len(*calls)]
		*calls = append(*calls, removeCall{instance.Name, force})
		return outcome, nil
	}, calls
}

func press(keys ...string) []tea.Msg {
	codes := map[string]tea.Key{
		"enter": {Code: tea.KeyEnter},
		"esc":   {Code: tea.KeyEscape},
		"up":    {Code: tea.KeyUp},
		"down":  {Code: tea.KeyDown},
		"left":  {Code: tea.KeyLeft},
		"right": {Code: tea.KeyRight},
	}
	messages := make([]tea.Msg, 0, len(keys))
	for _, name := range keys {
		key, ok := codes[name]
		if !ok {
			key = tea.Key{Code: rune(name[0]), Text: name}
		}
		messages = append(messages, tea.KeyPressMsg(key))
	}
	return messages
}

// drive feeds key presses and runs the commands they return, as the Bubble Tea runtime would,
// reporting whether the program quit.
func drive(model InstanceList, messages ...tea.Msg) (InstanceList, bool) {
	quit := false
	queue := append([]tea.Msg(nil), messages...)
	for len(queue) > 0 {
		msg := queue[0]
		queue = queue[1:]
		if _, ok := msg.(tea.QuitMsg); ok {
			quit = true
			continue
		}
		next, cmd := model.Update(msg)
		model = next.(InstanceList)
		if cmd != nil {
			queue = append([]tea.Msg{cmd()}, queue...)
		}
	}
	return model, quit
}

func screen(model InstanceList) string { return ansi.Strip(model.View().Content) }

func TestInstanceListRendersEveryInstanceWithItsPath(t *testing.T) {
	instances := fakeInstances(3)
	remove, _ := fakeRemove()

	view := screen(NewInstanceList(instances, remove))

	for _, instance := range instances {
		if !strings.Contains(view, instance.Name) || !strings.Contains(view, instance.Path) {
			t.Errorf("view lacks %s:\n%s", instance.Name, view)
		}
	}
}

func TestInstanceListShowsActionsAfterEnter(t *testing.T) {
	remove, _ := fakeRemove()

	model, _ := drive(NewInstanceList(fakeInstances(2), remove), press("enter")...)

	if view := screen(model); !strings.Contains(view, "open") || !strings.Contains(view, "remove") {
		t.Errorf("view:\n%s", view)
	}
}

func TestInstanceListOpensTheSelectedInstance(t *testing.T) {
	instances := fakeInstances(2)
	remove, calls := fakeRemove()

	model, quit := drive(NewInstanceList(instances, remove), press("down", "enter", "enter")...)

	if !quit || model.OpenPath != instances[1].Path || len(*calls) != 0 {
		t.Errorf("quit %v, open %q", quit, model.OpenPath)
	}
}

func TestInstanceListRemovesTheSelectedInstance(t *testing.T) {
	instances := fakeInstances(2)
	remove, calls := fakeRemove(sidestep.Removed)

	model, quit := drive(NewInstanceList(instances, remove), press("enter", "right", "enter")...)

	view := screen(model)
	if quit || len(*calls) != 1 || (*calls)[0] != (removeCall{instances[0].Name, false}) {
		t.Errorf("quit %v, calls %v", quit, *calls)
	}
	if strings.Contains(view, instances[0].Path) || !strings.Contains(view, "Moved \""+instances[0].Name+"\" to Trash.") {
		t.Errorf("view:\n%s", view)
	}
}

func TestInstanceListQuitsAfterRemovingTheLastInstance(t *testing.T) {
	remove, _ := fakeRemove(sidestep.Removed)

	_, quit := drive(NewInstanceList(fakeInstances(1), remove), press("enter", "right", "enter")...)

	if !quit {
		t.Error("did not quit")
	}
}

func TestInstanceListAsksBeforeForceRemovingADirtyInstance(t *testing.T) {
	instances := fakeInstances(1)
	remove, calls := fakeRemove(sidestep.Dirty, sidestep.Removed)

	asking, _ := drive(NewInstanceList(instances, remove), press("enter", "right", "enter")...)
	_, quit := drive(asking, press("y")...)

	if !strings.Contains(screen(asking), "has uncommitted changes — force remove? (y/n)") {
		t.Errorf("view:\n%s", screen(asking))
	}
	if !quit || len(*calls) != 2 || !(*calls)[1].force {
		t.Errorf("quit %v, calls %v", quit, *calls)
	}
}

func TestInstanceListKeepsTheInstanceAfterDecliningForce(t *testing.T) {
	instances := fakeInstances(1)
	remove, calls := fakeRemove(sidestep.Dirty)

	model, quit := drive(NewInstanceList(instances, remove), press("enter", "right", "enter", "n")...)

	if quit || len(*calls) != 1 || !strings.Contains(screen(model), instances[0].Path) {
		t.Errorf("quit %v, calls %v", quit, *calls)
	}
}

func TestInstanceListShowsARemovalError(t *testing.T) {
	failing := func(sidestep.Instance, bool) (sidestep.RemoveOutcome, error) {
		return "", errors.New("trash failed: permission denied")
	}

	model, _ := drive(NewInstanceList(fakeInstances(1), failing), press("enter", "right", "enter")...)

	if !strings.Contains(screen(model), "permission denied") {
		t.Errorf("view:\n%s", screen(model))
	}
}

func TestInstanceListQuitsOnQAndEscape(t *testing.T) {
	remove, _ := fakeRemove()
	for _, key := range []string{"q", "esc"} {
		if _, quit := drive(NewInstanceList(fakeInstances(1), remove), press(key)...); !quit {
			t.Errorf("%s did not quit", key)
		}
	}
	if _, quit := drive(NewInstanceList(fakeInstances(1), remove), press("enter", "esc")...); quit {
		t.Error("esc in the action bar quit instead of going back")
	}
}
