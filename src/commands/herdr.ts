import { resolve } from 'node:path';
import packageJson from '../../package.json' with { type: 'json' };
import { notifyHerdr } from '../herdr.js';
import { hookCommand, installPlugin, uninstallPlugin } from '../herdr-plugin.js';
import { pruneClosedWorkspace } from '../herdr-prune.js';

export const herdrInstallCommand = async (): Promise<void> => {
  const command = await hookCommand(resolve(process.argv[1] ?? ''), process.execPath);
  const installed = await installPlugin(command, packageJson.version);
  if (!installed) {
    process.exitCode = 1;
    return;
  }
  console.log('Instances of closed herdr workspaces are now pruned automatically.');
};

export const herdrUninstallCommand = async (): Promise<void> => {
  if (!(await uninstallPlugin())) process.exitCode = 1;
};

export const herdrPruneCommand = async (): Promise<void> => {
  const { outcome, instance } = await pruneClosedWorkspace(process.env.HERDR_PLUGIN_EVENT_JSON);
  if (outcome === 'removed' && instance) console.error(`Moved ${instance.name} to the Trash`);
  if (outcome === 'dirty' && instance) {
    console.error(`Kept ${instance.name}: uncommitted changes`);
    await notifyHerdr('sidestep kept an instance', `${instance.name} has uncommitted changes`);
  }
};
