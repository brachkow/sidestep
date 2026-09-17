import { faker } from '@faker-js/faker';
import { mkdtemp, realpath, rm, writeFile } from 'node:fs/promises';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { basename, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { fileExists } from './fs.js';

const CLI = fileURLToPath(new URL('./cli.ts', import.meta.url));
// mise shims resolve the version from the spawned process's cwd, which is a temp dir in these tests
const BUN = await execa('mise', ['which', 'bun']).then(({ stdout }) => stdout);

let home: string;
let root: string;

const runCli = (args: string[], cwd: string, extraEnv: Record<string, string> = {}) =>
  execa(BUN, [CLI, ...args], {
    cwd,
    reject: false,
    env: { SIDESTEP_HOME: home, HERDR_ENV: '', HERDR_WORKSPACE_ID: '', HERDR_SOCKET_PATH: '', ...extraEnv },
  });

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

  it('names the copy after the normalized branch argument plus a random postfix', async () => {
    const { stdout, exitCode } = await runCli(['create', 'My-Feature'], root);
    const instanceName = stdout.trim().split('\n').at(-1)!.split('/').at(-1)!;

    expect(exitCode).toBe(0);
    expect(instanceName).toMatch(new RegExp(`^${basename(root).toLowerCase()}-my-feature-[a-z]+-[a-z]+$`));
  });

  it('creates a git worktree with --worktree', async () => {
    await execa('git', ['init', '-b', 'main'], { cwd: root });
    await execa('git', ['add', '.'], { cwd: root });
    await execa(
      'git',
      ['-c', 'user.email=test@example.com', '-c', 'user.name=Test', 'commit', '-m', 'init', '--no-gpg-sign'],
      { cwd: root },
    );

    const { stdout, exitCode } = await runCli(['create', '--worktree'], root);
    const instancePath = stdout.trim().split('\n').at(-1)!;

    expect(exitCode).toBe(0);
    const list = await execa('git', ['worktree', 'list'], { cwd: root });
    expect(list.stdout).toContain(instancePath);
  });

  it('rejects --worktree outside a git repository', async () => {
    const result = await runCli(['create', '--worktree'], root);

    expect(result.exitCode).toBe(1);
    expect(result.stderr).toContain('requires a git repository');
  });

  it('refuses to run from inside an instance', async () => {
    const { stdout } = await runCli(['create'], root);
    const instancePath = stdout.trim().split('\n').at(-1)!;

    const nested = await runCli(['create'], instancePath);

    expect(nested.exitCode).toBe(1);
    expect(nested.stderr).toContain('sidestep instance');
  });
});

describe('sidestep clean', () => {
  it('reports what it would remove and keeps everything without confirmation', async () => {
    const { stdout } = await runCli(['create'], root);
    const instancePath = stdout.trim().split('\n').at(-1)!;
    const instanceName = instancePath.split('/').at(-1)!;

    const { stderr, exitCode } = await runCli(['clean'], root);

    expect(exitCode).toBe(0);
    expect(stderr).toContain(`Would move "${instanceName}" to Trash.`);
    expect(stderr).toContain('Aborted');
    expect(await fileExists(instancePath)).toBe(true);
  });
});

describe('sidestep create in a herdr pane', () => {
  it('opens a new focused workspace named after the clone, cd-ed into it', async () => {
    const received: string[] = [];
    const socketPath = join(home, 'herdr.sock');
    const server = createServer((socket) => {
      socket.on('data', (chunk) => {
        for (const line of chunk.toString().split('\n')) {
          if (line.trim() === '') continue;
          received.push(line);
          const request = JSON.parse(line) as { id: string };
          socket.write(`${JSON.stringify({ id: request.id, result: {} })}\n`);
        }
      });
    });
    await new Promise<void>((resolve) => server.listen(socketPath, resolve));

    try {
      const { stdout, stderr, exitCode } = await runCli(['create'], root, {
        HERDR_ENV: '1',
        HERDR_WORKSPACE_ID: 'wA',
        HERDR_SOCKET_PATH: socketPath,
      });
      const instancePath = stdout.trim().split('\n').at(-1)!;
      const instanceName = instancePath.split('/').at(-1)!;

      expect(exitCode).toBe(0);
      expect(stderr).not.toContain('Could not open herdr workspace');
      const request = JSON.parse(received[0]!) as {
        method: string;
        params: { label: string; cwd: string; focus: boolean };
      };
      expect(request.method).toBe('workspace.create');
      expect(request.params.label).toMatch(/^[a-z]+-[a-z]+$/);
      expect(request.params.cwd).toBe(instancePath);
      expect(request.params.focus).toBe(true);
      expect(instanceName).toBe(`${basename(root).toLowerCase()}-${request.params.label}`);
    } finally {
      await new Promise((resolve) => server.close(resolve));
    }
  });

  it('warns but succeeds when the herdr socket is unreachable', async () => {
    const { stdout, stderr, exitCode } = await runCli(['create'], root, {
      HERDR_ENV: '1',
      HERDR_WORKSPACE_ID: 'wA',
      HERDR_SOCKET_PATH: join(home, 'missing.sock'),
    });

    expect(exitCode).toBe(0);
    expect(stderr).toContain('Could not open herdr workspace');
    expect(stdout.trim().split('\n').at(-1)).toMatch(new RegExp(`^${home}/`));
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
