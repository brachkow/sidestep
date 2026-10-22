import { mkdtemp, mkdir, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join, sep } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { isInsideInstance, listInstances, sidestepHome } from './instances.js';

let home: string;

beforeEach(async () => {
  home = await mkdtemp(join(tmpdir(), 'sidestep-instances-'));
  process.env.SIDESTEP_HOME = home;
});

afterEach(async () => {
  delete process.env.SIDESTEP_HOME;
  await rm(home, { recursive: true, force: true });
});

describe('sidestepHome', () => {
  it('honours the SIDESTEP_HOME override', () => {
    expect(sidestepHome()).toBe(home);
  });

  it('defaults to ~/.sidestep', () => {
    delete process.env.SIDESTEP_HOME;

    expect(sidestepHome()).toMatch(new RegExp(`${sep}\\.sidestep$`));
  });
});

describe('listInstances', () => {
  it('returns an empty list when the sidestep home does not exist', async () => {
    await rm(home, { recursive: true, force: true });

    expect(await listInstances()).toEqual([]);
  });

  it('returns the directories inside each project directory', async () => {
    await mkdir(join(home, 'app', 'brave-otter'), { recursive: true });
    await mkdir(join(home, 'app', 'calm-fox'), { recursive: true });
    await mkdir(join(home, 'api', 'brave-otter'), { recursive: true });
    await writeFile(join(home, 'stray-file.txt'), 'not an instance');
    await writeFile(join(home, 'app', 'stray-file.txt'), 'not an instance');

    const instances = await listInstances();

    expect(instances.map((instance) => instance.name).sort()).toEqual([
      'api/brave-otter',
      'app/brave-otter',
      'app/calm-fox',
    ]);
  });

  it('skips hidden directories', async () => {
    await mkdir(join(home, '.herdr-plugin', 'hooks'), { recursive: true });
    await mkdir(join(home, 'app', '.cache'), { recursive: true });

    expect(await listInstances()).toEqual([]);
  });

  it('lists an instance from the flat layout as a whole', async () => {
    await mkdir(join(home, 'app-brave-otter', '.git'), { recursive: true });
    await mkdir(join(home, 'app-brave-otter', 'src'), { recursive: true });

    const instances = await listInstances();

    expect(instances.map((instance) => instance.name)).toEqual(['app-brave-otter']);
    expect(instances[0]?.path).toBe(join(home, 'app-brave-otter'));
  });

  it('reports absolute paths and creation dates', async () => {
    await mkdir(join(home, 'app', 'brave-otter'), { recursive: true });

    const [instance] = await listInstances();

    expect(instance?.path).toBe(join(home, 'app', 'brave-otter'));
    expect(instance?.createdAt).toBeInstanceOf(Date);
  });

  it('sorts instances by creation date', async () => {
    await mkdir(join(home, 'app', 'first'), { recursive: true });
    await mkdir(join(home, 'app', 'second'), { recursive: true });

    const instances = await listInstances();
    const timestamps = instances.map((instance) => instance.createdAt.getTime());

    expect(timestamps).toEqual([...timestamps].sort((a, b) => a - b));
  });
});

describe('isInsideInstance', () => {
  it('detects a path inside the sidestep home', () => {
    expect(isInsideInstance(join(home, 'app/brave-otter'))).toBe(true);
  });

  it('detects a nested path inside an instance', () => {
    expect(isInsideInstance(join(home, 'app/brave-otter', 'src'))).toBe(true);
  });

  it('detects a path with a .sidestep segment', () => {
    expect(isInsideInstance(['', 'projects', 'app', '.sidestep', 'brave-otter'].join(sep))).toBe(true);
  });

  it('accepts a regular project path', () => {
    expect(isInsideInstance(['', 'projects', 'app'].join(sep))).toBe(false);
  });
});
