import { linkedInstanceName, unlinkWorkspace } from './herdr-links.js';
import { type Instance, listInstances } from './instances.js';
import { removeInstance } from './removal.js';

export type PruneOutcome = 'removed' | 'dirty' | 'unlinked';

export type PruneResult = { outcome: PruneOutcome; instance?: Instance };

// Herdr passes the event payload as HERDR_PLUGIN_EVENT_JSON, either bare or wrapped in an envelope.
export const closedWorkspaceId = (eventJson: string | undefined): string | undefined => {
  if (eventJson === undefined) return undefined;
  let parsed: unknown;
  try {
    parsed = JSON.parse(eventJson);
  } catch {
    return undefined;
  }
  if (typeof parsed !== 'object' || parsed === null) return undefined;
  const envelope = parsed as { data?: unknown };
  const data = (typeof envelope.data === 'object' && envelope.data !== null ? envelope.data : parsed) as {
    type?: unknown;
    workspace_id?: unknown;
  };
  if (data.type !== undefined && data.type !== 'workspace_closed') return undefined;
  return typeof data.workspace_id === 'string' ? data.workspace_id : undefined;
};

export const pruneClosedWorkspace = async (eventJson: string | undefined): Promise<PruneResult> => {
  const workspaceId = closedWorkspaceId(eventJson);
  if (workspaceId === undefined) return { outcome: 'unlinked' };
  const name = await linkedInstanceName(workspaceId);
  if (name === undefined) return { outcome: 'unlinked' };
  const instance = (await listInstances()).find((candidate) => candidate.name === name);
  // The workspace is gone either way, so the link goes with it and a later workspace cannot inherit it.
  await unlinkWorkspace(workspaceId);
  if (!instance) return { outcome: 'unlinked' };
  return { outcome: await removeInstance(instance), instance };
};
