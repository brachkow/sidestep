import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { moveToTrash } from './trash.js';
import { linkedInstanceName, linkWorkspace } from './herdr-links.js';
import { closedWorkspaceId, pruneClosedWorkspace } from './herdr-prune.js';

vi.mock('./trash.js', () => ({ moveToTrash: vi.fn(async () => undefined) }));

let home: string;

const closedEvent = (workspaceId: string): string =>
  JSON.stringify({ type: 'workspace_closed', workspace_id: workspaceId, workspace: { label: 'brave-otter' } });

const addInstance = async (name: string): Promise<string> => {
  const path = join(home, name);
  await mkdir(path, { recursive: true });
  return path;
};

const initGitRepo = async (cwd: string) => {
  await execa('git', ['init'], { cwd });
  await writeFile(join(cwd, 'tracked.txt'), 'committed content');
  await execa('git', ['add', '.'], { cwd });
  await execa(
    'git',
    ['-c', 'user.email=test@example.com', '-c', 'user.name=Test', 'commit', '-m', 'init', '--no-gpg-sign'],
    { cwd },
  );
};

beforeEach(async () => {
  home = await mkdtemp(join(tmpdir(), 'sidestep-prune-'));
  process.env.SIDESTEP_HOME = home;
  vi.mocked(moveToTrash).mockClear();
});

afterEach(async () => {
  delete process.env.SIDESTEP_HOME;
  await rm(home, { recursive: true, force: true });
});

describe('closedWorkspaceId', () => {
  it('reads the id from a bare event payload', () => {
    expect(closedWorkspaceId(closedEvent('w3'))).toBe('w3');
  });

  it('reads the id from an event envelope', () => {
    const envelope = JSON.stringify({
      event: 'workspace_closed',
      data: { type: 'workspace_closed', workspace_id: 'w3' },
    });

    expect(closedWorkspaceId(envelope)).toBe('w3');
  });

  it('ignores another event type', () => {
    expect(closedWorkspaceId(JSON.stringify({ type: 'workspace_focused', workspace_id: 'w3' }))).toBeUndefined();
  });

  it.each([undefined, '', 'not json', '{}', '[]'])('ignores %j', (payload) => {
    expect(closedWorkspaceId(payload)).toBeUndefined();
  });
});

describe('pruneClosedWorkspace', () => {
  it('moves the linked instance to the trash', async () => {
    const path = await addInstance('app-brave-otter');
    await linkWorkspace('w3', 'app-brave-otter');

    const result = await pruneClosedWorkspace(closedEvent('w3'));

    expect(result.outcome).toBe('removed');
    expect(moveToTrash).toHaveBeenCalledWith(path);
  });

  it('forgets the workspace after removing it', async () => {
    await addInstance('app-brave-otter');
    await linkWorkspace('w3', 'app-brave-otter');

    await pruneClosedWorkspace(closedEvent('w3'));

    expect(await linkedInstanceName('w3')).toBeUndefined();
  });

  it('keeps an instance with uncommitted changes', async () => {
    const path = await addInstance('app-brave-otter');
    await initGitRepo(path);
    await writeFile(join(path, 'tracked.txt'), 'modified content');
    await linkWorkspace('w3', 'app-brave-otter');

    const result = await pruneClosedWorkspace(closedEvent('w3'));

    expect(result.outcome).toBe('dirty');
    expect(result.instance?.name).toBe('app-brave-otter');
    expect(moveToTrash).not.toHaveBeenCalled();
  });

  it('forgets the workspace even when it keeps the instance', async () => {
    const path = await addInstance('app-brave-otter');
    await initGitRepo(path);
    await writeFile(join(path, 'untracked.txt'), 'new file');
    await linkWorkspace('w3', 'app-brave-otter');

    await pruneClosedWorkspace(closedEvent('w3'));

    expect(await linkedInstanceName('w3')).toBeUndefined();
  });

  it('ignores a workspace that no instance is linked to', async () => {
    await addInstance('app-brave-otter');

    const result = await pruneClosedWorkspace(closedEvent('w9'));

    expect(result.outcome).toBe('unlinked');
    expect(moveToTrash).not.toHaveBeenCalled();
  });

  it('ignores an event it cannot parse', async () => {
    expect((await pruneClosedWorkspace('not json')).outcome).toBe('unlinked');
  });
});
