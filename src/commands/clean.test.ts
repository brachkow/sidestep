import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { execa } from 'execa';
import trash from 'trash';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanCommand } from './clean.js';

vi.mock('trash', () => ({ default: vi.fn(async () => undefined) }));

let home: string;
let errors: string[];

const addInstance = async (name: string): Promise<string> => {
  const path = join(home, name);
  await mkdir(path, { recursive: true });
  await writeFile(join(path, 'index.ts'), 'export const a = 1;');
  return path;
};

const addDirtyInstance = async (name: string): Promise<string> => {
  const path = await addInstance(name);
  await execa('git', ['init'], { cwd: path });
  await execa('git', ['add', '.'], { cwd: path });
  await execa(
    'git',
    ['-c', 'user.email=test@example.com', '-c', 'user.name=Test', 'commit', '-m', 'init', '--no-gpg-sign'],
    { cwd: path },
  );
  await writeFile(join(path, 'index.ts'), 'export const a = 2;');
  return path;
};

beforeEach(async () => {
  home = await mkdtemp(join(tmpdir(), 'sidestep-clean-'));
  process.env.SIDESTEP_HOME = home;
  errors = [];
  vi.spyOn(console, 'error').mockImplementation((line: string) => errors.push(line));
  vi.mocked(trash).mockClear();
});

afterEach(async () => {
  delete process.env.SIDESTEP_HOME;
  vi.restoreAllMocks();
  await rm(home, { recursive: true, force: true });
});

describe('cleanCommand', () => {
  it('lists what it would remove before touching anything', async () => {
    await addInstance('app-brave-otter');

    await cleanCommand({});

    expect(errors).toContainEqual('Would move "app-brave-otter" to Trash.');
  });

  it('removes nothing without confirmation', async () => {
    await addInstance('app-brave-otter');

    await cleanCommand({});

    expect(trash).not.toHaveBeenCalled();
    expect(errors).toContainEqual('Aborted — nothing was removed.');
  });

  it('removes every instance when confirmation is skipped with --yes', async () => {
    const first = await addInstance('app-brave-otter');
    const second = await addInstance('app-merry-koala');

    await cleanCommand({ yes: true });

    expect(trash).toHaveBeenCalledWith(first);
    expect(trash).toHaveBeenCalledWith(second);
  });

  it('reports instances with uncommitted changes as skipped in the dry run', async () => {
    await addDirtyInstance('app-brave-otter');

    await cleanCommand({ yes: true });

    expect(errors).toContainEqual('Would skip "app-brave-otter" — uncommitted changes (use --force).');
    expect(trash).not.toHaveBeenCalled();
  });

  it('removes instances with uncommitted changes when forced', async () => {
    const path = await addDirtyInstance('app-brave-otter');

    await cleanCommand({ yes: true, force: true });

    expect(trash).toHaveBeenCalledWith(path);
  });

  it('stops when every instance has uncommitted changes', async () => {
    await addDirtyInstance('app-brave-otter');

    await cleanCommand({ yes: true });

    expect(errors).toContainEqual('Nothing to remove.');
  });

  it('says so when there are no instances at all', async () => {
    await cleanCommand({});

    expect(errors).toEqual(['No instances to remove.']);
  });
});
