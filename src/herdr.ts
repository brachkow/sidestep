import { createConnection } from 'node:net';

const RESPONSE_TIMEOUT_MS = 500;

type HerdrResponse = { id?: unknown; result?: unknown; error?: unknown };

type HerdrRequest = {
  id: string;
  method: string;
  params: Record<string, unknown>;
};

export const isInsideHerdr = (): boolean =>
  Boolean(process.env.HERDR_ENV && process.env.HERDR_WORKSPACE_ID && process.env.HERDR_SOCKET_PATH);

const sendRequest = (socketPath: string, request: HerdrRequest): Promise<boolean> =>
  new Promise((resolve) => {
    const socket = createConnection(socketPath);
    let buffer = '';
    const finish = (ok: boolean) => {
      socket.destroy();
      resolve(ok);
    };
    socket.setTimeout(RESPONSE_TIMEOUT_MS, () => finish(false));
    socket.on('error', () => finish(false));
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
          finish(response.error === undefined && 'result' in response);
          return;
        } catch {
          finish(false);
          return;
        }
      }
    });
  });

export const openHerdrTab = async (label: string, cwd: string): Promise<boolean> => {
  const socketPath = process.env.HERDR_SOCKET_PATH;
  const workspaceId = process.env.HERDR_WORKSPACE_ID;
  if (!socketPath || !workspaceId) return false;
  return sendRequest(socketPath, {
    id: 'sidestep-tab-create',
    method: 'tab.create',
    params: { workspace_id: workspaceId, label, cwd, focus: true },
  });
};
