import { mkdtemp, rm } from 'node:fs/promises';
import { createServer, type Server } from 'node:net';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { isInsideHerdr, notifyHerdr, openHerdrWorkspace } from './herdr.js';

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
  it('detects a herdr pane from the environment', () => {
    expect(isInsideHerdr()).toBe(true);
  });

  it.each(['HERDR_ENV', 'HERDR_SOCKET_PATH'])('requires %s', (variable) => {
    delete process.env[variable];

    expect(isInsideHerdr()).toBe(false);
  });
});

describe('openHerdrWorkspace', () => {
  it('sends a focused workspace.create request with label and cwd', async () => {
    const received = await startServer((request) => ({ id: request.id, result: {} }));

    await openHerdrWorkspace('brave-otter', '/instances/app-brave-otter');

    const request = JSON.parse(received[0]!) as {
      method: string;
      params: { label: string; cwd: string; focus: boolean };
    };
    expect(request.method).toBe('workspace.create');
    expect(request.params.label).toBe('brave-otter');
    expect(request.params.cwd).toBe('/instances/app-brave-otter');
    expect(request.params.focus).toBe(true);
  });

  it('returns the workspace id from the response', async () => {
    await startServer((request) => ({
      id: request.id,
      result: { type: 'workspace_created', workspace: { workspace_id: 'w7', label: 'brave-otter' } },
    }));

    expect(await openHerdrWorkspace('brave-otter', '/instances/app-brave-otter')).toEqual({ workspaceId: 'w7' });
  });

  it('reports success without an id when the response omits the workspace', async () => {
    await startServer((request) => ({ id: request.id, result: {} }));

    expect(await openHerdrWorkspace('brave-otter', '/instances/app-brave-otter')).toEqual({ workspaceId: undefined });
  });

  it('resolves undefined on an error response', async () => {
    await startServer((request) => ({ id: request.id, error: { message: 'invalid cwd' } }));

    expect(await openHerdrWorkspace('brave-otter', '/instances/app-brave-otter')).toBeUndefined();
  });

  it('resolves undefined when the socket does not exist', async () => {
    expect(await openHerdrWorkspace('brave-otter', '/instances/app-brave-otter')).toBeUndefined();
  });

  it('resolves undefined when the server never responds', async () => {
    await startServer(() => null);

    expect(await openHerdrWorkspace('brave-otter', '/instances/app-brave-otter')).toBeUndefined();
  });
});

describe('notifyHerdr', () => {
  it('sends a notification.show request', async () => {
    const received = await startServer((request) => ({ id: request.id, result: {} }));

    const shown = await notifyHerdr('sidestep kept an instance', 'app-brave-otter has uncommitted changes');

    const request = JSON.parse(received[0]!) as { method: string; params: { title: string; body: string } };
    expect(shown).toBe(true);
    expect(request.method).toBe('notification.show');
    expect(request.params.title).toBe('sidestep kept an instance');
    expect(request.params.body).toBe('app-brave-otter has uncommitted changes');
  });

  it('resolves false when the socket does not exist', async () => {
    expect(await notifyHerdr('sidestep kept an instance')).toBe(false);
  });
});
