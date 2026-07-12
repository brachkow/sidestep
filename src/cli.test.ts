import { faker } from '@faker-js/faker';
import { mkdtemp, realpath, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { basename, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { fileExists } from './fs.js';

const CLI = fileURLToPath(new URL('./cli.ts', import.meta.url));
const TSX = fileURLToPath(new URL('../node_modules/.bin/tsx', import.meta.url));

let home: string;
let root: string;

const runCli = (args: string[], cwd: string) =>
  execa(TSX, [CLI, ...args], { cwd, reject: false, env: { SIDESTEP_HOME: home } });

beforeEach(async () => {
  home = await realpath(await mkdtemp(join(tmpdir(), 'sidestep-cli-home-')));
  root = await realpath(await mkdtemp(join(tmpdir(), 'sidestep-cli-')));
  await writeFile(join(root, 'index.ts'), faker.lorem.sentence());
});

afterEach(async () => {
  await rm(home, { recursive: true, force: true });
  await rm(root, { recursive: true, force: true });
});

describe('sidestep create', () => {
  it('prints the instance path in the sidestep home as the last line of stdout', async () => {
    const { stdout, exitCode } = await runCli(['create'], root);
    const lastLine = stdout.trim().split('\n').at(-1);

    expect(exitCode).toBe(0);
    expect(lastLine).toMatch(new RegExp(`^${home}/${basename(root).toLowerCase()}-[a-z]+-[a-z]+$`));
    expect(await fileExists(join(lastLine!, 'index.ts'))).toBe(true);
  });

  it('runs as the default command when invoked with no arguments', async () => {
    const { stdout, exitCode } = await runCli([], root);
    const lastLine = stdout.trim().split('\n').at(-1);

    expect(exitCode).toBe(0);
    expect(lastLine).toMatch(new RegExp(`^${home}/${basename(root).toLowerCase()}-[a-z]+-[a-z]+$`));
  });

  it('refuses to run from inside an instance', async () => {
    const { stdout } = await runCli(['create'], root);
    const instancePath = stdout.trim().split('\n').at(-1)!;

    const nested = await runCli(['create'], instancePath);

    expect(nested.exitCode).toBe(1);
    expect(nested.stderr).toContain('sidestep instance');
  });
});

describe('sidestep list', () => {
  it('prints a plain list when stdout is not a TTY', async () => {
    const { stdout } = await runCli(['create'], root);
    const instanceName = stdout.trim().split('\n').at(-1)!.split('/').at(-1)!;

    const list = await runCli(['list'], root);

    expect(list.exitCode).toBe(0);
    expect(list.stdout).toContain(instanceName);
    expect(list.stdout).not.toContain('↑/↓');
  });

  it('rejects --interactive without a TTY', async () => {
    const list = await runCli(['list', '--interactive'], root);

    expect(list.exitCode).toBe(1);
    expect(list.stderr).toContain('TTY');
  });

  it('reports when there are no instances', async () => {
    const list = await runCli(['list'], root);

    expect(list.stdout).toContain('No instances');
  });
});

describe('sidestep remove', () => {
  it('errors on an unknown instance name', async () => {
    const result = await runCli(['remove', 'missing-name'], root);

    expect(result.exitCode).toBe(1);
    expect(result.stderr).toContain('No instance named "missing-name"');
  });
});
