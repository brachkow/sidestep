import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { execa } from 'execa';
import trash from 'trash';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fileExists } from './fs.js';
import type { Instance } from './instances.js';
import { previewRemoval, removeInstance } from './removal.js';

vi.mock('trash', () => ({ default: vi.fn(async () => undefined) }));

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
  vi.mocked(trash).mockClear();
});

afterEach(async () => {
  await rm(dir, { recursive: true, force: true });
});

describe('removeInstance', () => {
  it('moves a non-git instance to the trash', async () => {
    const outcome = await removeInstance(instanceFor(dir));

    expect(outcome).toBe('removed');
    expect(trash).toHaveBeenCalledWith(dir);
  });

  it('moves a clean git instance to the trash', async () => {
    await initGitRepo(dir);

    const outcome = await removeInstance(instanceFor(dir));

    expect(outcome).toBe('removed');
    expect(trash).toHaveBeenCalledWith(dir);
  });

  it('refuses a git instance with uncommitted changes', async () => {
    await initGitRepo(dir);
    await writeFile(join(dir, 'tracked.txt'), 'modified content');

    const outcome = await removeInstance(instanceFor(dir));

    expect(outcome).toBe('dirty');
    expect(trash).not.toHaveBeenCalled();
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
    expect(trash).toHaveBeenCalledWith(dir);
  });
});

describe('previewRemoval', () => {
  it('reports a clean instance as removable without touching it', async () => {
    await initGitRepo(dir);

    const outcome = await previewRemoval(instanceFor(dir));

    expect(outcome).toBe('removed');
    expect(trash).not.toHaveBeenCalled();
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
    expect(trash).toHaveBeenCalledWith(worktree);
  });

  it('refuses a worktree with uncommitted changes', async () => {
    const worktree = await worktreeFixture();
    await writeFile(join(worktree, 'tracked.txt'), 'modified content');

    const outcome = await removeInstance(instanceFor(worktree));

    expect(outcome).toBe('dirty');
    expect(trash).not.toHaveBeenCalled();
  });
});

describe('removeInstance in a project directory', () => {
  const addInstance = async (name: string): Promise<Instance> => {
    const path = join(dir, 'app', name);
    await mkdir(path, { recursive: true });
    return { name: `app/${name}`, path, createdAt: new Date() };
  };

  beforeEach(() => {
    process.env.SIDESTEP_HOME = dir;
    vi.mocked(trash).mockImplementation(async (path) => {
      await rm(String(path), { recursive: true });
    });
  });

  afterEach(() => {
    delete process.env.SIDESTEP_HOME;
    vi.mocked(trash).mockImplementation(async () => undefined);
  });

  it('removes the project directory with its last instance', async () => {
    const instance = await addInstance('brave-otter');

    await removeInstance(instance);

    expect(await fileExists(join(dir, 'app'))).toBe(false);
  });

  it('keeps the project directory while other instances remain', async () => {
    const instance = await addInstance('brave-otter');
    await addInstance('calm-fox');

    await removeInstance(instance);

    expect(await fileExists(join(dir, 'app', 'calm-fox'))).toBe(true);
  });

  it('keeps the sidestep home when removing a flat instance', async () => {
    const path = join(dir, 'app-brave-otter');
    await mkdir(path);

    await removeInstance({ name: 'app-brave-otter', path, createdAt: new Date() });

    expect(await fileExists(dir)).toBe(true);
  });
});
