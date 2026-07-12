import { mkdtemp, rm } from 'node:fs/promises';
import { createServer, type Server } from 'node:net';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { isInsideHerdr, openHerdrTab } from './herdr.js';

let dir: string;
let socketPath: string;
let server: Server | null;

const startServer = (respond: (request: { id: string }) => object | null): Promise<string[]> => {
  const received: string[] = [];
  server = createServer((socket) => {
    socket.on('data', (chunk) => {
      for (const line of chunk.toString().split('\n')) {
        if (line.trim() === '') continue;
        received.push(line);
        const response = respond(JSON.parse(line) as { id: string });
        if (response) socket.write(`${JSON.stringify(response)}\n`);
      }
    });
  });
  return new Promise((resolve) => server!.listen(socketPath, () => resolve(received)));
};

beforeEach(async () => {
  dir = await mkdtemp(join(tmpdir(), 'sidestep-herdr-'));
  socketPath = join(dir, 'herdr.sock');
  server = null;
  process.env.HERDR_ENV = '1';
  process.env.HERDR_WORKSPACE_ID = 'wA';
  process.env.HERDR_SOCKET_PATH = socketPath;
});

afterEach(async () => {
  delete process.env.HERDR_ENV;
  delete process.env.HERDR_WORKSPACE_ID;
  delete process.env.HERDR_SOCKET_PATH;
  if (server) await new Promise((resolve) => server!.close(resolve));
  await rm(dir, { recursive: true, force: true });
});

describe('isInsideHerdr', () => {
  it('detects a herdr tab from the environment', () => {
    expect(isInsideHerdr()).toBe(true);
  });

  it.each(['HERDR_ENV', 'HERDR_WORKSPACE_ID', 'HERDR_SOCKET_PATH'])('requires %s', (variable) => {
    delete process.env[variable];

    expect(isInsideHerdr()).toBe(false);
  });
});

describe('openHerdrTab', () => {
  it('sends a focused tab.create request for the workspace with label and cwd', async () => {
    const received = await startServer((request) => ({ id: request.id, result: {} }));

    await openHerdrTab('brave-otter', '/instances/app-brave-otter');

    const request = JSON.parse(received[0]!) as {
      method: string;
      params: { workspace_id: string; label: string; cwd: string; focus: boolean };
    };
    expect(request.method).toBe('tab.create');
    expect(request.params.workspace_id).toBe('wA');
    expect(request.params.label).toBe('brave-otter');
    expect(request.params.cwd).toBe('/instances/app-brave-otter');
    expect(request.params.focus).toBe(true);
  });

  it('resolves true on a result response', async () => {
    await startServer((request) => ({ id: request.id, result: {} }));

    expect(await openHerdrTab('brave-otter', '/instances/app-brave-otter')).toBe(true);
  });

  it('resolves false on an error response', async () => {
    await startServer((request) => ({ id: request.id, error: { message: 'no such workspace' } }));

    expect(await openHerdrTab('brave-otter', '/instances/app-brave-otter')).toBe(false);
  });

  it('resolves false when the socket does not exist', async () => {
    expect(await openHerdrTab('brave-otter', '/instances/app-brave-otter')).toBe(false);
  });

  it('resolves false when the server never responds', async () => {
    await startServer(() => null);

    expect(await openHerdrTab('brave-otter', '/instances/app-brave-otter')).toBe(false);
  });
});
