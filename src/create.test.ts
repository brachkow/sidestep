import { faker } from '@faker-js/faker';
import { mkdtemp, mkdir, readdir, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { basename, join } from 'node:path';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { createInstance } from './create.js';
import { fileExists } from './fs.js';

let home: string;
let root: string;

const quiet = { log: () => {} };

const initGitRepo = async (cwd: string) => {
  await execa('git', ['init'], { cwd });
  await execa('git', ['add', '.'], { cwd });
  await execa(
    'git',
    ['-c', 'user.email=test@example.com', '-c', 'user.name=Test', 'commit', '-m', 'init', '--no-gpg-sign'],
    { cwd },
  );
};

const currentBranch = async (cwd: string): Promise<string> => {
  const { stdout } = await execa('git', ['rev-parse', '--abbrev-ref', 'HEAD'], { cwd });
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
  it('creates a copy in the sidestep home named after the project plus two random words', async () => {
    const result = await createInstance(root, quiet);

    expect(result.name).toMatch(new RegExp(`^${basename(root).toLowerCase()}-[a-z]+-[a-z]+$`));
    expect(result.path).toBe(join(home, result.name));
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
    expect(await readdir(home)).toHaveLength(2);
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

  it('keeps the instance when the branch name is invalid', async () => {
    await initGitRepo(root);

    const result = await createInstance(root, { ...quiet, branch: 'not..valid' });

    expect(result.branchCreated).toBe(false);
    expect(await fileExists(join(result.path, 'index.ts'))).toBe(true);
  });
});
