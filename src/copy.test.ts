import { faker } from '@faker-js/faker';
import { lstat, mkdtemp, mkdir, readlink, rm, symlink, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { copyProject } from './copy.js';
import { fileExists } from './fs.js';

let root: string;
let destination: string;

const addFile = async (relativePath: string) => {
  await mkdir(join(root, relativePath, '..'), { recursive: true });
  await writeFile(join(root, relativePath), faker.lorem.sentence());
};

beforeEach(async () => {
  root = await mkdtemp(join(tmpdir(), 'sidestep-copy-'));
  destination = join(root, '.sidestep', 'brave-otter');
});

afterEach(async () => {
  await rm(root, { recursive: true, force: true });
});

describe('copyProject', () => {
  it('copies regular files', async () => {
    await addFile('index.ts');
    await addFile(join('src', 'main.ts'));

    await copyProject(root, destination);

    expect(await fileExists(join(destination, 'index.ts'))).toBe(true);
    expect(await fileExists(join(destination, 'src', 'main.ts'))).toBe(true);
  });

  it('copies dotfiles and the .git directory', async () => {
    await addFile('.env');
    await addFile(join('.git', 'HEAD'));

    await copyProject(root, destination);

    expect(await fileExists(join(destination, '.env'))).toBe(true);
    expect(await fileExists(join(destination, '.git', 'HEAD'))).toBe(true);
  });

  it('skips node_modules at the top level', async () => {
    await addFile(join('node_modules', 'pkg', 'index.js'));

    await copyProject(root, destination);

    expect(await fileExists(join(destination, 'node_modules'))).toBe(false);
  });

  it('skips nested node_modules', async () => {
    await addFile(join('packages', 'app', 'node_modules', 'pkg', 'index.js'));
    await addFile(join('packages', 'app', 'index.ts'));

    await copyProject(root, destination);

    expect(await fileExists(join(destination, 'packages', 'app', 'index.ts'))).toBe(true);
    expect(await fileExists(join(destination, 'packages', 'app', 'node_modules'))).toBe(false);
  });

  it('skips build outputs by default', async () => {
    await addFile(join('dist', 'bundle.js'));
    await addFile(join('.next', 'build-manifest.json'));
    await addFile(join('coverage', 'index.html'));
    await addFile('index.ts');

    await copyProject(root, destination);

    expect(await fileExists(join(destination, 'dist'))).toBe(false);
    expect(await fileExists(join(destination, '.next'))).toBe(false);
    expect(await fileExists(join(destination, 'coverage'))).toBe(false);
    expect(await fileExists(join(destination, 'index.ts'))).toBe(true);
  });

  it('replaces the defaults with the patterns from .sidestepignore', async () => {
    await writeFile(join(root, '.sidestepignore'), 'secrets/\n');
    await addFile(join('secrets', 'token.txt'));
    await addFile(join('dist', 'bundle.js'));

    await copyProject(root, destination);

    expect(await fileExists(join(destination, 'secrets'))).toBe(false);
    expect(await fileExists(join(destination, 'dist', 'bundle.js'))).toBe(true);
  });

  it('never copies the .sidestep directory itself', async () => {
    await addFile(join('.sidestep', 'existing-instance', 'file.txt'));
    await addFile('index.ts');

    await copyProject(root, destination);

    expect(await fileExists(join(destination, '.sidestep'))).toBe(false);
    expect(await fileExists(join(destination, 'index.ts'))).toBe(true);
  });

  it('copies empty directories', async () => {
    await mkdir(join(root, 'empty'));

    await copyProject(root, destination);

    expect((await lstat(join(destination, 'empty'))).isDirectory()).toBe(true);
  });

  it('recreates symlinks instead of copying their targets', async () => {
    await addFile('index.ts');
    await symlink('index.ts', join(root, 'link.ts'));

    await copyProject(root, destination);

    expect((await lstat(join(destination, 'link.ts'))).isSymbolicLink()).toBe(true);
    expect(await readlink(join(destination, 'link.ts'))).toBe('index.ts');
  });

  it('returns the number of copied files, excluding skipped directories', async () => {
    await addFile('index.ts');
    await addFile(join('src', 'main.ts'));
    await addFile(join('node_modules', 'pkg', 'index.js'));

    expect(await copyProject(root, destination)).toBe(2);
  });

  it('copies more files than the copy concurrency allows at once', async () => {
    const names = Array.from({ length: 50 }, (_, index) => `file-${index}.ts`);
    for (const name of names) await addFile(join('src', name));

    const copied = await copyProject(root, destination);

    expect(copied).toBe(50);
    expect(await Promise.all(names.map((name) => fileExists(join(destination, 'src', name))))).not.toContain(false);
  });

  it('reports progress from zero to the total file count', async () => {
    await addFile('index.ts');
    await addFile(join('src', 'main.ts'));
    await addFile(join('src', 'other.ts'));
    const calls: Array<[number, number]> = [];

    await copyProject(root, destination, (copied, total) => calls.push([copied, total]));

    expect(calls).toEqual([
      [0, 3],
      [1, 3],
      [2, 3],
      [3, 3],
    ]);
  });
});
