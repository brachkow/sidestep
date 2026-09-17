import { chmod, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { hookCommand, PLUGIN_ID, pluginDir, pluginManifest } from './herdr-plugin.js';

let home: string;

beforeEach(async () => {
  home = await mkdtemp(join(tmpdir(), 'sidestep-plugin-'));
  process.env.SIDESTEP_HOME = home;
});

afterEach(async () => {
  delete process.env.SIDESTEP_HOME;
  await rm(home, { recursive: true, force: true });
});

describe('pluginDir', () => {
  it('hides the plugin from the instance list', () => {
    expect(pluginDir()).toBe(join(home, '.herdr-plugin'));
  });
});

describe('hookCommand', () => {
  it('runs an executable entry directly', async () => {
    const entry = join(home, 'sidestep');
    await writeFile(entry, '#!/bin/sh\n');
    await chmod(entry, 0o755);

    expect(await hookCommand(entry, '/usr/bin/node')).toEqual([entry, 'herdr', 'prune']);
  });

  it('runs a non-executable entry through the runtime', async () => {
    const entry = join(home, 'cli.js');
    await writeFile(entry, '');
    await chmod(entry, 0o644);

    expect(await hookCommand(entry, '/usr/bin/node')).toEqual(['/usr/bin/node', entry, 'herdr', 'prune']);
  });

  it('runs the compiled binary through its own path', async () => {
    expect(await hookCommand('/$bunfs/root/sidestep', '/usr/local/bin/sidestep')).toEqual(['/usr/local/bin/sidestep', 'herdr', 'prune']);
  });
});

describe('pluginManifest', () => {
  it('hooks the prune command onto workspace.closed', () => {
    const manifest = pluginManifest(['/usr/bin/node', '/opt/sidestep/cli.js', 'herdr', 'prune'], '1.2.3');

    expect(manifest).toContain(`id = "${PLUGIN_ID}"`);
    expect(manifest).toContain('on = "workspace.closed"');
    expect(manifest).toContain('command = ["/usr/bin/node","/opt/sidestep/cli.js","herdr","prune"]');
    expect(manifest).toContain('version = "1.2.3"');
  });
});
