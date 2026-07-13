import { mkdtemp, mkdir, realpath, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { pruneWorktrees, worktreeParent } from './git.js';

let dir: string;
let repo: string;
let worktree: string;

const initRepo = async () => {
  await mkdir(repo);
  await execa('git', ['init', '-b', 'main'], { cwd: repo });
  await execa(
    'git',
    ['-c', 'user.email=test@example.com', '-c', 'user.name=Test', 'commit', '-m', 'init', '--no-gpg-sign', '--allow-empty'],
    { cwd: repo },
  );
};

const addWorktreeFixture = async () => {
  await execa('git', ['worktree', 'add', '-b', 'wt-branch', worktree], { cwd: repo });
};

beforeEach(async () => {
  dir = await realpath(await mkdtemp(join(tmpdir(), 'sidestep-git-')));
  repo = join(dir, 'repo');
  worktree = join(dir, 'wt');
});

afterEach(async () => {
  await rm(dir, { recursive: true, force: true });
});

describe('worktreeParent', () => {
  it('resolves the parent repository of a worktree', async () => {
    await initRepo();
    await addWorktreeFixture();

    expect(await worktreeParent(worktree)).toBe(repo);
  });

  it('returns null for a regular repository', async () => {
    await initRepo();

    expect(await worktreeParent(repo)).toBe(null);
  });

  it('returns null for a non-git directory', async () => {
    expect(await worktreeParent(dir)).toBe(null);
  });
});

describe('pruneWorktrees', () => {
  it('drops the record of a deleted worktree', async () => {
    await initRepo();
    await addWorktreeFixture();
    await rm(worktree, { recursive: true, force: true });

    await pruneWorktrees(repo);

    const { stdout } = await execa('git', ['worktree', 'list'], { cwd: repo });
    expect(stdout).not.toContain(worktree);
  });
});
