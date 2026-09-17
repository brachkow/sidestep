import { constants } from 'node:fs';
import { access, mkdir, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { execa } from 'execa';
import { sidestepHome } from './instances.js';
import { moveToTrash } from './trash.js';

export const PLUGIN_ID = 'sidestep.prune';

// workspace.closed hooks landed with the plugin event API; herdr refuses to link below this version.
const MIN_HERDR_VERSION = '0.8.0';

export const pluginDir = (): string => join(sidestepHome(), '.herdr-plugin');

const herdrBin = (): string => process.env.HERDR_BIN_PATH ?? 'herdr';

export const pluginManifest = (command: string[], version: string): string => `id = "${PLUGIN_ID}"
name = "sidestep auto-prune"
version = "${version}"
min_herdr_version = "${MIN_HERDR_VERSION}"
description = "Move a sidestep instance to the Trash when its herdr workspace closes"
platforms = ["linux", "macos"]

[[events]]
on = "workspace.closed"
command = ${JSON.stringify(command)}
`;

// Herdr runs hook commands without a shell. Inside the compiled binary the entry is a virtual path and only
// the runtime points at the file on disk; when run from source, the entry needs the runtime in front of it.
const COMPILED_ENTRY_PREFIX = '/$bunfs/';

export const hookCommand = async (entry: string, runtime: string): Promise<string[]> => {
  if (entry.startsWith(COMPILED_ENTRY_PREFIX)) return [runtime, 'herdr', 'prune'];
  const executable = await access(entry, constants.X_OK).then(
    () => true,
    () => false,
  );
  return [...(executable ? [] : [runtime]), entry, 'herdr', 'prune'];
};

export type PluginOptions = { log?: (line: string) => void };

export const installPlugin = async (
  command: string[],
  version: string,
  options: PluginOptions = {},
): Promise<boolean> => {
  const log = options.log ?? ((line: string) => console.error(line));
  const dir = pluginDir();
  await mkdir(dir, { recursive: true });
  await writeFile(join(dir, 'herdr-plugin.toml'), pluginManifest(command, version));
  const { exitCode, stdout, stderr } = await execa(herdrBin(), ['plugin', 'link', dir, '--enabled'], {
    reject: false,
  });
  if (exitCode !== 0) {
    log(`herdr plugin link failed: ${stderr || stdout}`);
    return false;
  }
  log(`Linked ${PLUGIN_ID} from ${dir}`);
  return true;
};

export const uninstallPlugin = async (options: PluginOptions = {}): Promise<boolean> => {
  const log = options.log ?? ((line: string) => console.error(line));
  const { exitCode, stdout, stderr } = await execa(herdrBin(), ['plugin', 'unlink', PLUGIN_ID], { reject: false });
  if (exitCode !== 0) {
    log(`herdr plugin unlink failed: ${stderr || stdout}`);
    return false;
  }
  await moveToTrash(pluginDir()).catch(() => undefined);
  log(`Unlinked ${PLUGIN_ID}`);
  return true;
};
