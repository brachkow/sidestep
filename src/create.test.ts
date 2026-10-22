import { faker } from '@faker-js/faker';
import { mkdtemp, mkdir, readdir, rm, stat, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { basename, join } from 'node:path';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { createInstance } from './create.js';
import { fileExists } from './fs.js';

let home: string;
let root: string;

const quiet = { log: () => {} };

const commit = async (cwd: string, message: string) => {
  await execa('git', ['add', '.'], { cwd });
  await execa(
    'git',
    [
      '-c',
      'user.email=test@example.com',
      '-c',
      'user.name=Test',
      'commit',
      '-m',
      message,
      '--no-gpg-sign',
      '--allow-empty',
    ],
    { cwd },
  );
};

const initGitRepo = async (cwd: string, defaultBranch = 'main') => {
  await execa('git', ['init', '-b', defaultBranch], { cwd });
  await commit(cwd, 'init');
};

const currentBranch = async (cwd: string): Promise<string> => {
  const { stdout } = await execa('git', ['rev-parse', '--abbrev-ref', 'HEAD'], { cwd });
  return stdout.trim();
};

const revParse = async (cwd: string, ref: string): Promise<string> => {
  const { stdout } = await execa('git', ['rev-parse', ref], { cwd });
  return stdout.trim();
};

beforeEach(async () => {
  home = await mkdtemp(join(tmpdir(), 'sidestep-home-'));
  process.env.SIDESTEP_HOME = home;
  root = await mkdtemp(join(tmpdir(), 'sidestep-create-'));
  await writeFile(join(root, 'index.ts'), faker.lorem.sentence());
});

afterEach(async () => {
  delete process.env.SIDESTEP_HOME;
  await rm(home, { recursive: true, force: true });
  await rm(root, { recursive: true, force: true });
});

describe('createInstance', () => {
  it('creates a copy in a project directory of the sidestep home named with two random words', async () => {
    const result = await createInstance(root, quiet);

    expect(result.shortName).toMatch(/^[a-z]+-[a-z]+$/);
    expect(result.name).toBe(`${basename(root).toLowerCase()}/${result.shortName}`);
    expect(result.path).toBe(join(home, basename(root).toLowerCase(), result.shortName));
    expect(await fileExists(join(result.path, 'index.ts'))).toBe(true);
  });

  it('leaves no trace in the project directory', async () => {
    await createInstance(root, quiet);

    expect(await readdir(root)).toEqual(['index.ts']);
  });

  it('creates distinct instances on repeated runs', async () => {
    const first = await createInstance(root, quiet);
    const second = await createInstance(root, quiet);

    expect(second.name).not.toBe(first.name);
    expect(await readdir(join(home, basename(root).toLowerCase()))).toHaveLength(2);
  });

  it('does not copy a stray project-level .sidestep directory', async () => {
    await mkdir(join(root, '.sidestep', 'legacy-instance'), { recursive: true });

    const result = await createInstance(root, quiet);

    expect(await fileExists(join(result.path, '.sidestep'))).toBe(false);
  });

  it('refuses to run from inside an instance', async () => {
    const { path } = await createInstance(root, quiet);

    await expect(createInstance(path, quiet)).rejects.toThrow(/inside a sidestep instance/);
  });

  it('runs no setup steps when nothing is discoverable', async () => {
    const result = await createInstance(root, quiet);

    expect(result.setupResults).toEqual([]);
  });

  it('logs the copied file count and elapsed time', async () => {
    const logs: string[] = [];

    await createInstance(root, { log: (line) => logs.push(line) });

    expect(logs).toContainEqual(expect.stringMatching(/^Copied 1 file in \d+(\.\d+)?(ms|s)$/));
  });

  it('reports copy progress through the onCopyProgress callback', async () => {
    const calls: Array<[number, number]> = [];

    await createInstance(root, { ...quiet, onCopyProgress: (copied, total) => calls.push([copied, total]) });

    expect(calls).toEqual([
      [0, 1],
      [1, 1],
    ]);
  });

  it('creates and checks out the given branch inside the copy', async () => {
    await initGitRepo(root);

    const result = await createInstance(root, { ...quiet, branch: 'my-feature' });

    expect(result.branchCreated).toBe(true);
    expect(await currentBranch(result.path)).toBe('my-feature');
  });

  it('leaves the original project on its own branch', async () => {
    await initGitRepo(root);
    const originalBranch = await currentBranch(root);

    await createInstance(root, { ...quiet, branch: 'my-feature' });

    expect(await currentBranch(root)).toBe(originalBranch);
  });

  it('skips branch creation in a non-git project', async () => {
    const result = await createInstance(root, { ...quiet, branch: 'my-feature' });

    expect(result.branchCreated).toBe(false);
    expect(await fileExists(join(result.path, 'index.ts'))).toBe(true);
  });

  it('keeps the instance when the branch already exists', async () => {
    await initGitRepo(root);

    const result = await createInstance(root, { ...quiet, branch: 'main' });

    expect(result.branchCreated).toBe(false);
    expect(await fileExists(join(result.path, 'index.ts'))).toBe(true);
  });

  it('creates the branch from main even when another branch is checked out', async () => {
    await initGitRepo(root);
    await execa('git', ['switch', '-c', 'feature'], { cwd: root });
    await commit(root, 'feature work');

    const result = await createInstance(root, { ...quiet, branch: 'my-fix' });

    expect(await currentBranch(result.path)).toBe('my-fix');
    expect(await revParse(result.path, 'my-fix')).toBe(await revParse(result.path, 'main'));
    expect(await revParse(result.path, 'my-fix')).not.toBe(await revParse(result.path, 'feature'));
  });

  it('falls back to master when there is no main', async () => {
    await initGitRepo(root, 'master');
    await execa('git', ['switch', '-c', 'feature'], { cwd: root });
    await commit(root, 'feature work');

    const result = await createInstance(root, { ...quiet, branch: 'my-fix' });

    expect(await revParse(result.path, 'my-fix')).toBe(await revParse(result.path, 'master'));
  });

  it('branches from the current HEAD when neither main nor master exists', async () => {
    await initGitRepo(root, 'develop');
    await commit(root, 'more work');
    const headBefore = await revParse(root, 'HEAD');

    const result = await createInstance(root, { ...quiet, branch: 'my-fix' });

    expect(await revParse(result.path, 'my-fix')).toBe(headBefore);
  });

  it('normalizes the branch name to lowercase kebab case', async () => {
    await initGitRepo(root);

    const result = await createInstance(root, { ...quiet, branch: 'Fix Login' });

    expect(await currentBranch(result.path)).toBe('fix-login');
  });

  it('uses the normalized branch name as the copy name', async () => {
    await initGitRepo(root);

    const result = await createInstance(root, { ...quiet, branch: 'Fix Login' });

    expect(result.shortName).toBe('fix-login');
    expect(result.name).toBe(`${basename(root).toLowerCase()}/fix-login`);
  });

  it('adds a random postfix when an instance for the branch already exists', async () => {
    await initGitRepo(root);
    const first = await createInstance(root, { ...quiet, branch: 'fix-login' });

    const second = await createInstance(root, { ...quiet, branch: 'fix-login' });

    expect(second.shortName).toMatch(/^fix-login-[a-z]+-[a-z]+$/);
    expect(second.name).not.toBe(first.name);
  });

  it('checks out a branch named after the short name when no branch is given', async () => {
    await initGitRepo(root);

    const result = await createInstance(root, quiet);

    expect(result.branchCreated).toBe(true);
    expect(await currentBranch(result.path)).toBe(result.shortName);
  });

  it('branches the default branch from main when another branch is checked out', async () => {
    await initGitRepo(root);
    await execa('git', ['switch', '-c', 'feature'], { cwd: root });
    await commit(root, 'feature work');

    const result = await createInstance(root, quiet);

    expect(await revParse(result.path, result.shortName)).toBe(await revParse(result.path, 'main'));
  });

  it('keeps the current branch when the project has uncommitted changes', async () => {
    await initGitRepo(root);
    await writeFile(join(root, 'index.ts'), faker.lorem.sentence());

    const result = await createInstance(root, quiet);

    expect(result.branchCreated).toBe(false);
    expect(await currentBranch(result.path)).toBe('main');
  });

  it('keeps the current branch when the project has untracked files', async () => {
    await initGitRepo(root);
    await writeFile(join(root, 'notes.md'), faker.lorem.sentence());

    const result = await createInstance(root, quiet);

    expect(result.branchCreated).toBe(false);
    expect(await currentBranch(result.path)).toBe('main');
  });

  it('creates the named branch even when the project has uncommitted changes', async () => {
    await initGitRepo(root);
    await writeFile(join(root, 'index.ts'), faker.lorem.sentence());

    const result = await createInstance(root, { ...quiet, branch: 'my-feature' });

    expect(result.branchCreated).toBe(true);
    expect(await currentBranch(result.path)).toBe('my-feature');
  });

  it('creates a git worktree when the worktree option is set', async () => {
    await initGitRepo(root);

    const result = await createInstance(root, { ...quiet, worktree: true });

    expect((await stat(join(result.path, '.git'))).isFile()).toBe(true);
    expect(await fileExists(join(result.path, 'index.ts'))).toBe(true);
    const { stdout } = await execa('git', ['worktree', 'list'], { cwd: root });
    expect(stdout).toContain(result.path);
  });

  it('names the worktree branch after the short name when no branch is given', async () => {
    await initGitRepo(root);

    const result = await createInstance(root, { ...quiet, worktree: true });

    expect(await currentBranch(result.path)).toBe(result.shortName);
  });

  it('creates the worktree on the normalized branch from main', async () => {
    await initGitRepo(root);
    await execa('git', ['switch', '-c', 'feature'], { cwd: root });
    await commit(root, 'feature work');

    const result = await createInstance(root, { ...quiet, worktree: true, branch: 'Fix Login' });

    expect(result.branchCreated).toBe(true);
    expect(await currentBranch(result.path)).toBe('fix-login');
    expect(await revParse(result.path, 'fix-login')).toBe(await revParse(result.path, 'main'));
  });

  it('refuses the worktree option outside a git repository', async () => {
    await expect(createInstance(root, { ...quiet, worktree: true })).rejects.toThrow(/requires a git repository/);
  });
});
