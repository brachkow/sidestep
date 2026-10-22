import { mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { faker } from '@faker-js/faker';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { linkedInstanceName, linkWorkspace, LINKS_FILE, unlinkWorkspace } from './herdr-links.js';
import { listInstances } from './instances.js';

let home: string;

const addInstance = async (name: string): Promise<string> => {
  await mkdir(join(home, name), { recursive: true });
  return name;
};

beforeEach(async () => {
  home = await mkdtemp(join(tmpdir(), 'sidestep-links-'));
  process.env.SIDESTEP_HOME = home;
});

afterEach(async () => {
  delete process.env.SIDESTEP_HOME;
  await rm(home, { recursive: true, force: true });
});

describe('linkWorkspace', () => {
  it('remembers the instance of a workspace', async () => {
    const name = await addInstance('app/brave-otter');

    await linkWorkspace('w3', name);

    expect(await linkedInstanceName('w3')).toBe(name);
  });

  it('keeps links for other workspaces', async () => {
    await linkWorkspace('w3', await addInstance('app/brave-otter'));
    await linkWorkspace('w4', await addInstance('app/merry-koala'));

    expect(await linkedInstanceName('w3')).toBe('app/brave-otter');
    expect(await linkedInstanceName('w4')).toBe('app/merry-koala');
  });

  it('drops links whose instance is gone', async () => {
    const removed = await addInstance('app/brave-otter');
    await linkWorkspace('w3', removed);
    await rm(join(home, removed), { recursive: true });

    await linkWorkspace('w4', await addInstance('app/merry-koala'));

    expect(await linkedInstanceName('w3')).toBeUndefined();
  });

  it('is not listed as an instance', async () => {
    await linkWorkspace('w3', await addInstance('app/brave-otter'));

    expect((await listInstances()).map((instance) => instance.name)).toEqual(['app/brave-otter']);
  });
});

describe('linkedInstanceName', () => {
  it('returns nothing for an unknown workspace', async () => {
    expect(await linkedInstanceName(faker.string.alphanumeric(4))).toBeUndefined();
  });

  it('ignores a corrupted links file', async () => {
    await writeFile(join(home, LINKS_FILE), 'not json');

    expect(await linkedInstanceName('w3')).toBeUndefined();
  });
});

describe('unlinkWorkspace', () => {
  it('forgets a workspace', async () => {
    await linkWorkspace('w3', await addInstance('app/brave-otter'));

    await unlinkWorkspace('w3');

    expect(await linkedInstanceName('w3')).toBeUndefined();
    expect(await readFile(join(home, LINKS_FILE), 'utf8')).toContain('{}');
  });

  it('does nothing for an unknown workspace', async () => {
    await expect(unlinkWorkspace('w9')).resolves.toBeUndefined();
  });
});
