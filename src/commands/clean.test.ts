import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { moveToTrash } from '../trash.js';
import { selectInstancesToClean } from '../ui/clean.js';
import { cleanCommand } from './clean.js';

vi.mock('../trash.js', () => ({ moveToTrash: vi.fn(async () => undefined) }));
vi.mock('../ui/clean.js', () => ({ selectInstancesToClean: vi.fn() }));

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
  vi.mocked(moveToTrash).mockClear();
});

afterEach(async () => {
  delete process.env.SIDESTEP_HOME;
  vi.restoreAllMocks();
  await rm(home, { recursive: true, force: true });
});

describe('cleanCommand without a terminal', () => {
  it('lists what it would remove before touching anything', async () => {
    await addInstance('app-brave-otter');

    await cleanCommand({});

    expect(errors).toContainEqual('Would move "app-brave-otter" to Trash.');
  });

  it('removes nothing without confirmation', async () => {
    await addInstance('app-brave-otter');

    await cleanCommand({});

    expect(moveToTrash).not.toHaveBeenCalled();
    expect(errors).toContainEqual('Aborted — nothing was removed.');
  });

  it('removes every instance when confirmation is skipped with --yes', async () => {
    const first = await addInstance('app-brave-otter');
    const second = await addInstance('app-merry-koala');

    await cleanCommand({ yes: true });

    expect(moveToTrash).toHaveBeenCalledWith(first);
    expect(moveToTrash).toHaveBeenCalledWith(second);
  });

  it('reports instances with uncommitted changes as skipped in the dry run', async () => {
    await addDirtyInstance('app-brave-otter');

    await cleanCommand({ yes: true });

    expect(errors).toContainEqual('Would skip "app-brave-otter" — uncommitted changes (use --force).');
    expect(moveToTrash).not.toHaveBeenCalled();
  });

  it('removes instances with uncommitted changes when forced', async () => {
    const path = await addDirtyInstance('app-brave-otter');

    await cleanCommand({ yes: true, force: true });

    expect(moveToTrash).toHaveBeenCalledWith(path);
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

describe('cleanCommand in a terminal', () => {
  beforeEach(() => {
    Object.defineProperty(process.stdin, 'isTTY', { value: true, configurable: true });
    Object.defineProperty(process.stdout, 'isTTY', { value: true, configurable: true });
    vi.mocked(selectInstancesToClean).mockReset();
  });

  afterEach(() => {
    Reflect.deleteProperty(process.stdin, 'isTTY');
    Reflect.deleteProperty(process.stdout, 'isTTY');
  });

  it('offers every instance as a candidate, flagging the dirty ones', async () => {
    await addInstance('app-brave-otter');
    await addDirtyInstance('app-merry-koala');
    vi.mocked(selectInstancesToClean).mockResolvedValue([]);

    await cleanCommand({});

    const [candidates] = vi.mocked(selectInstancesToClean).mock.calls[0]!;
    expect(candidates.map(({ instance, dirty }) => [instance.name, dirty])).toEqual([
      ['app-brave-otter', false],
      ['app-merry-koala', true],
    ]);
  });

  it('removes only the instances that came back checked', async () => {
    const kept = await addInstance('app-brave-otter');
    const picked = await addInstance('app-merry-koala');
    vi.mocked(selectInstancesToClean).mockImplementation(async (candidates) =>
      candidates.filter(({ instance }) => instance.path === picked),
    );

    await cleanCommand({});

    expect(moveToTrash).toHaveBeenCalledWith(picked);
    expect(moveToTrash).not.toHaveBeenCalledWith(kept);
  });

  it('force-removes a checked instance that has uncommitted changes', async () => {
    const path = await addDirtyInstance('app-brave-otter');
    vi.mocked(selectInstancesToClean).mockImplementation(async (candidates) => candidates);

    await cleanCommand({});

    expect(moveToTrash).toHaveBeenCalledWith(path);
  });

  it('preselects dirty instances when --force is passed', async () => {
    await addDirtyInstance('app-brave-otter');
    vi.mocked(selectInstancesToClean).mockResolvedValue([]);

    await cleanCommand({ force: true });

    expect(selectInstancesToClean).toHaveBeenCalledWith(expect.anything(), true);
  });

  it('removes nothing when the selection is cancelled', async () => {
    await addInstance('app-brave-otter');
    vi.mocked(selectInstancesToClean).mockResolvedValue(null);

    await cleanCommand({});

    expect(moveToTrash).not.toHaveBeenCalled();
    expect(errors).toContainEqual('Aborted — nothing was removed.');
  });
});
