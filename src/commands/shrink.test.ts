import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { moveToTrash } from '../trash.js';
import { shrinkCommand } from './shrink.js';

vi.mock('../trash.js', () => ({ moveToTrash: vi.fn(async () => undefined) }));

let home: string;
let errors: string[];

const addInstanceWith = async (name: string, ...directories: string[]) => {
  for (const directory of directories) {
    await mkdir(join(home, name, directory), { recursive: true });
    await writeFile(join(home, name, directory, 'file.txt'), 'x'.repeat(1024));
  }
  await mkdir(join(home, name), { recursive: true });
};

beforeEach(async () => {
  home = await mkdtemp(join(tmpdir(), 'sidestep-shrink-cmd-'));
  process.env.SIDESTEP_HOME = home;
  errors = [];
  vi.spyOn(console, 'error').mockImplementation((line: string) => errors.push(line));
  vi.mocked(moveToTrash).mockClear();
});

afterEach(async () => {
  delete process.env.SIDESTEP_HOME;
  vi.restoreAllMocks();
  await rm(home, { recursive: true, force: true });
});

describe('shrinkCommand', () => {
  it('reports how much it freed and where from', async () => {
    await addInstanceWith('app-brave-otter', 'node_modules');
    await addInstanceWith('app-merry-koala', 'node_modules', '.wrangler');

    await shrinkCommand();

    expect(errors.at(-1)).toMatch(/^Freed .+ from 3 directories across 2 instances\.$/);
  });

  it('counts a single directory in the singular', async () => {
    await addInstanceWith('app-brave-otter', 'node_modules');

    await shrinkCommand();

    expect(errors.at(-1)).toMatch(/from 1 directory across 1 instance\.$/);
  });

  it('says so when the instances are already small', async () => {
    await addInstanceWith('app-brave-otter', 'src');

    await shrinkCommand();

    expect(errors).toEqual(['Nothing to shrink.']);
    expect(moveToTrash).not.toHaveBeenCalled();
  });

  it('says so when there are no instances at all', async () => {
    await shrinkCommand();

    expect(errors).toEqual(['No instances to shrink.']);
  });
});
