package sidestep

import "encoding/json"

// PruneOutcome says what PruneClosedWorkspace did.
type PruneOutcome string

const (
	PruneRemoved PruneOutcome = "removed"
	// PruneDirty means the instance has uncommitted changes and was kept.
	PruneDirty PruneOutcome = "dirty"
	// PruneUnlinked means no instance belonged to the workspace.
	PruneUnlinked PruneOutcome = "unlinked"
)

// PruneResult carries the instance when there was one.
type PruneResult struct {
	Outcome  PruneOutcome
	Instance *Instance
}

type closedEvent struct {
	Type        *string `json:"type"`
	WorkspaceID any     `json:"workspace_id"`
}

// ClosedWorkspaceID reads the workspace id from HERDR_PLUGIN_EVENT_JSON, which herdr sends either
// bare or wrapped in an envelope under "data".
func ClosedWorkspaceID(eventJSON string) (string, bool) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal([]byte(eventJSON), &envelope); err != nil || envelope == nil {
		return "", false
	}
	payload := []byte(eventJSON)
	if data, ok := envelope["data"]; ok {
		var inner map[string]json.RawMessage
		if json.Unmarshal(data, &inner) == nil && inner != nil {
			payload = data
		}
	}
	var event closedEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return "", false
	}
	if event.Type != nil && *event.Type != "workspace_closed" {
		return "", false
	}
	id, ok := event.WorkspaceID.(string)
	return id, ok
}

// PruneClosedWorkspace moves the instance linked to a closed workspace to the Trash.
func PruneClosedWorkspace(eventJSON string) (PruneResult, error) {
	workspaceID, ok := ClosedWorkspaceID(eventJSON)
	if !ok {
		return PruneResult{Outcome: PruneUnlinked}, nil
	}
	name, ok := LinkedInstanceName(workspaceID)
	if !ok {
		return PruneResult{Outcome: PruneUnlinked}, nil
	}
	instance, found, err := FindInstance(name)
	if err != nil {
		return PruneResult{}, err
	}
	// The workspace is gone either way, so the link goes with it and a later workspace cannot inherit it.
	if err := UnlinkWorkspace(workspaceID); err != nil {
		return PruneResult{}, err
	}
	if !found {
		return PruneResult{Outcome: PruneUnlinked}, nil
	}
	outcome, err := RemoveInstance(instance, false)
	if err != nil {
		return PruneResult{}, err
	}
	pruneOutcome := map[RemoveOutcome]PruneOutcome{Removed: PruneRemoved, Dirty: PruneDirty}[outcome]
	return PruneResult{Outcome: pruneOutcome, Instance: &instance}, nil
}
