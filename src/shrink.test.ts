import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { moveToTrash } from './trash.js';
import type { Instance } from './instances.js';
import { findShrinkTargets, shrinkInstances } from './shrink.js';

vi.mock('./trash.js', () => ({ moveToTrash: vi.fn(async () => undefined) }));

let home: string;

const quiet = { log: () => {} };

const addInstance = async (name: string): Promise<Instance> => {
  const path = join(home, name);
  await mkdir(path, { recursive: true });
  return { name, path, createdAt: new Date() };
};

const addDir = async (instance: Instance, relativePath: string) => {
  await mkdir(join(instance.path, relativePath), { recursive: true });
  await writeFile(join(instance.path, relativePath, 'file.txt'), 'x'.repeat(1024));
};

beforeEach(async () => {
  home = await mkdtemp(join(tmpdir(), 'sidestep-shrink-'));
  vi.mocked(moveToTrash).mockClear();
});

afterEach(async () => {
  await rm(home, { recursive: true, force: true });
});

describe('findShrinkTargets', () => {
  it('finds node_modules and .wrangler in an instance', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, 'node_modules');
    await addDir(instance, '.wrangler');

    const targets = await findShrinkTargets([instance]);

    expect(targets.map((target) => target.path).sort()).toEqual(
      [join(instance.path, '.wrangler'), join(instance.path, 'node_modules')].sort(),
    );
  });

  it.each(['.venv', 'target', 'Pods', '.gradle', '_build'])(
    'finds the %s directory of a non-JavaScript project',
    async (directory) => {
      const instance = await addInstance('app-brave-otter');
      await addDir(instance, directory);

      const targets = await findShrinkTargets([instance]);

      expect(targets.map((target) => target.path)).toEqual([join(instance.path, directory)]);
    },
  );

  it('finds nested directories in a monorepo', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, join('packages', 'api', 'node_modules'));
    await addDir(instance, join('packages', 'api', '.wrangler'));

    const targets = await findShrinkTargets([instance]);

    expect(targets).toHaveLength(2);
  });

  it('does not descend into a directory it already found', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, join('node_modules', 'pkg', 'node_modules'));

    const targets = await findShrinkTargets([instance]);

    expect(targets.map((target) => target.path)).toEqual([join(instance.path, 'node_modules')]);
  });

  it('leaves the rest of the instance alone', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, 'src');
    await addDir(instance, join('src', 'components'));

    expect(await findShrinkTargets([instance])).toEqual([]);
  });

  it('never looks inside .git', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, join('.git', 'node_modules'));

    expect(await findShrinkTargets([instance])).toEqual([]);
  });

  it('ignores a file that happens to be named node_modules', async () => {
    const instance = await addInstance('app-brave-otter');
    await writeFile(join(instance.path, 'node_modules'), 'not a directory');

    expect(await findShrinkTargets([instance])).toEqual([]);
  });

  it('covers every instance', async () => {
    const first = await addInstance('app-brave-otter');
    const second = await addInstance('app-merry-koala');
    await addDir(first, 'node_modules');
    await addDir(second, 'node_modules');

    const targets = await findShrinkTargets([first, second]);

    expect(targets.map((target) => target.instance.name).sort()).toEqual(['app-brave-otter', 'app-merry-koala']);
  });

  it('measures how much each directory takes up', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, 'node_modules');

    const [target] = await findShrinkTargets([instance]);

    expect(target!.bytes).toBeGreaterThan(0);
  });
});

describe('shrinkInstances', () => {
  it('moves every target to the trash in one call', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, 'node_modules');
    await addDir(instance, '.wrangler');

    await shrinkInstances([instance], quiet);

    expect(moveToTrash).toHaveBeenCalledTimes(1);
    expect(vi.mocked(moveToTrash).mock.calls[0]![0]).toHaveLength(2);
  });

  it('reports the total size it freed', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, 'node_modules');

    const { bytes, targets } = await shrinkInstances([instance], quiet);

    expect(targets).toHaveLength(1);
    expect(bytes).toBe(targets[0]!.bytes);
  });

  it('logs each directory it moves', async () => {
    const instance = await addInstance('app-brave-otter');
    await addDir(instance, 'node_modules');
    const logs: string[] = [];

    await shrinkInstances([instance], { log: (line) => logs.push(line) });

    expect(logs).toEqual([expect.stringContaining('app-brave-otter/node_modules')]);
  });

  it('touches nothing when there is nothing to shrink', async () => {
    const instance = await addInstance('app-brave-otter');

    const { targets, bytes } = await shrinkInstances([instance], quiet);

    expect(targets).toEqual([]);
    expect(bytes).toBe(0);
    expect(moveToTrash).not.toHaveBeenCalled();
  });
});
