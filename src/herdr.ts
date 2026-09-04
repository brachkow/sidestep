import { createConnection } from 'node:net';

const RESPONSE_TIMEOUT_MS = 500;

type HerdrResponse = { id?: unknown; result?: unknown; error?: unknown };

type HerdrRequest = {
  id: string;
  method: string;
  params: Record<string, unknown>;
};

export type HerdrWorkspace = { workspaceId?: string };

export const isInsideHerdr = (): boolean => Boolean(process.env.HERDR_ENV && process.env.HERDR_SOCKET_PATH);

const sendRequest = (socketPath: string, request: HerdrRequest): Promise<Record<string, unknown> | undefined> =>
  new Promise((resolve) => {
    const socket = createConnection(socketPath);
    let buffer = '';
    const finish = (result: Record<string, unknown> | undefined) => {
      socket.destroy();
      resolve(result);
    };
    socket.setTimeout(RESPONSE_TIMEOUT_MS, () => finish(undefined));
    socket.on('error', () => finish(undefined));
    socket.on('connect', () => {
      socket.write(`${JSON.stringify(request)}\n`);
    });
    socket.on('data', (chunk) => {
      buffer += chunk.toString();
      const lines = buffer.split('\n');
      buffer = lines.pop() ?? '';
      for (const line of lines) {
        if (line.trim() === '') continue;
        try {
          const response = JSON.parse(line) as HerdrResponse;
          if (response.id !== request.id) continue;
          const ok = response.error === undefined && 'result' in response;
          finish(ok ? ((response.result as Record<string, unknown> | null) ?? {}) : undefined);
          return;
        } catch {
          finish(undefined);
          return;
        }
      }
    });
  });

export const openHerdrWorkspace = async (label: string, cwd: string): Promise<HerdrWorkspace | undefined> => {
  const socketPath = process.env.HERDR_SOCKET_PATH;
  if (!socketPath) return undefined;
  const result = await sendRequest(socketPath, {
    id: 'sidestep-workspace-create',
    method: 'workspace.create',
    params: { label, cwd, focus: true },
  });
  if (!result) return undefined;
  const workspace = result.workspace as { workspace_id?: unknown } | undefined;
  return { workspaceId: typeof workspace?.workspace_id === 'string' ? workspace.workspace_id : undefined };
};

export const notifyHerdr = async (title: string, body?: string): Promise<boolean> => {
  const socketPath = process.env.HERDR_SOCKET_PATH;
  if (!socketPath) return false;
  const result = await sendRequest(socketPath, {
    id: 'sidestep-notification-show',
    method: 'notification.show',
    params: { title, ...(body === undefined ? {} : { body }), sound: 'none' },
  });
  return result !== undefined;
};
