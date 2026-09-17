import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { moveToTrash } from './trash.js';
import type { Instance } from './instances.js';
import { previewRemoval, removeInstance } from './removal.js';

vi.mock('./trash.js', () => ({ moveToTrash: vi.fn(async () => undefined) }));

let dir: string;

const instanceFor = (path: string): Instance => ({ name: 'brave-otter', path, createdAt: new Date() });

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
  dir = await mkdtemp(join(tmpdir(), 'sidestep-removal-'));
  vi.mocked(moveToTrash).mockClear();
});

afterEach(async () => {
  await rm(dir, { recursive: true, force: true });
});

describe('removeInstance', () => {
  it('moves a non-git instance to the trash', async () => {
    const outcome = await removeInstance(instanceFor(dir));

    expect(outcome).toBe('removed');
    expect(moveToTrash).toHaveBeenCalledWith(dir);
  });

  it('moves a clean git instance to the trash', async () => {
    await initGitRepo(dir);

    const outcome = await removeInstance(instanceFor(dir));

    expect(outcome).toBe('removed');
    expect(moveToTrash).toHaveBeenCalledWith(dir);
  });

  it('refuses a git instance with uncommitted changes', async () => {
    await initGitRepo(dir);
    await writeFile(join(dir, 'tracked.txt'), 'modified content');

    const outcome = await removeInstance(instanceFor(dir));

    expect(outcome).toBe('dirty');
    expect(moveToTrash).not.toHaveBeenCalled();
  });

  it('refuses a git instance with untracked files', async () => {
    await initGitRepo(dir);
    await writeFile(join(dir, 'untracked.txt'), 'new file');

    const outcome = await removeInstance(instanceFor(dir));

    expect(outcome).toBe('dirty');
  });

  it('removes a dirty instance when forced', async () => {
    await initGitRepo(dir);
    await writeFile(join(dir, 'untracked.txt'), 'new file');

    const outcome = await removeInstance(instanceFor(dir), { force: true });

    expect(outcome).toBe('removed');
    expect(moveToTrash).toHaveBeenCalledWith(dir);
  });
});

describe('previewRemoval', () => {
  it('reports a clean instance as removable without touching it', async () => {
    await initGitRepo(dir);

    const outcome = await previewRemoval(instanceFor(dir));

    expect(outcome).toBe('removed');
    expect(moveToTrash).not.toHaveBeenCalled();
  });

  it('reports a dirty instance as dirty', async () => {
    await initGitRepo(dir);
    await writeFile(join(dir, 'untracked.txt'), 'new file');

    expect(await previewRemoval(instanceFor(dir))).toBe('dirty');
  });

  it('reports a dirty instance as removable when forced', async () => {
    await initGitRepo(dir);
    await writeFile(join(dir, 'untracked.txt'), 'new file');

    expect(await previewRemoval(instanceFor(dir), { force: true })).toBe('removed');
  });
});

describe('removeInstance on a worktree instance', () => {
  const worktreeFixture = async () => {
    const repo = join(dir, 'repo');
    const worktree = join(dir, 'wt');
    await mkdir(repo);
    await initGitRepo(repo);
    await execa('git', ['worktree', 'add', '-b', 'wt-branch', worktree], { cwd: repo });
    return worktree;
  };

  it('moves a clean worktree to the trash', async () => {
    const worktree = await worktreeFixture();

    const outcome = await removeInstance(instanceFor(worktree));

    expect(outcome).toBe('removed');
    expect(moveToTrash).toHaveBeenCalledWith(worktree);
  });

  it('refuses a worktree with uncommitted changes', async () => {
    const worktree = await worktreeFixture();
    await writeFile(join(worktree, 'tracked.txt'), 'modified content');

    const outcome = await removeInstance(instanceFor(worktree));

    expect(outcome).toBe('dirty');
    expect(moveToTrash).not.toHaveBeenCalled();
  });
});
