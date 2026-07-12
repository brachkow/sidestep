import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { detectSetupSteps, runSetupSteps, type SetupStep } from './discovery.js';
import { fileExists } from './fs.js';

let instanceDir: string;

const noopLog = () => {};

beforeEach(async () => {
  instanceDir = await mkdtemp(join(tmpdir(), 'sidestep-discovery-'));
});

afterEach(async () => {
  await rm(instanceDir, { recursive: true, force: true });
});

describe('detectSetupSteps', () => {
  it('returns no steps for an empty project', async () => {
    expect(await detectSetupSteps(instanceDir)).toEqual([]);
  });

  it('runs mise trust then mise install when mise.toml exists', async () => {
    await writeFile(join(instanceDir, 'mise.toml'), '[tools]');

    const steps = await detectSetupSteps(instanceDir);

    expect(steps.map((step) => `${step.command} ${step.args.join(' ')}`)).toEqual(['mise trust', 'mise install']);
  });

  it('detects a hidden .mise.toml config', async () => {
    await writeFile(join(instanceDir, '.mise.toml'), '[tools]');

    const steps = await detectSetupSteps(instanceDir);

    expect(steps.map((step) => step.command)).toEqual(['mise', 'mise']);
  });

  it.each([
    ['pnpm-lock.yaml', 'pnpm'],
    ['yarn.lock', 'yarn'],
    ['package-lock.json', 'npm'],
    ['bun.lockb', 'bun'],
  ])('maps %s to %s install', async (lockfile, packageManager) => {
    await writeFile(join(instanceDir, lockfile), '');

    const steps = await detectSetupSteps(instanceDir);

    expect(steps).toEqual([{ title: `${packageManager} install`, command: packageManager, args: ['install'] }]);
  });

  it('orders mise steps before the package manager install', async () => {
    await writeFile(join(instanceDir, 'mise.toml'), '[tools]');
    await writeFile(join(instanceDir, 'pnpm-lock.yaml'), '');

    const steps = await detectSetupSteps(instanceDir);

    expect(steps.map((step) => step.title)).toEqual(['mise trust', 'mise install', 'pnpm install']);
  });
});

describe('runSetupSteps', () => {
  const nodeStep = (title: string, script: string): SetupStep => ({
    title,
    command: process.execPath,
    args: ['-e', script],
  });

  it('runs steps inside the instance directory', async () => {
    const step = nodeStep('touch marker', 'require("node:fs").writeFileSync("marker.txt", "ok")');

    const results = await runSetupSteps([step], instanceDir, noopLog);

    expect(results).toEqual([{ step, ok: true }]);
    expect(await fileExists(join(instanceDir, 'marker.txt'))).toBe(true);
  });

  it('reports a failing step without throwing', async () => {
    const step = nodeStep('always fails', 'process.exit(1)');

    const results = await runSetupSteps([step], instanceDir, noopLog);

    expect(results).toHaveLength(1);
    expect(results[0]?.ok).toBe(false);
    expect(results[0]?.error).toBeTruthy();
  });

  it('continues to the next step after a failure', async () => {
    const failing = nodeStep('always fails', 'process.exit(1)');
    const following = nodeStep('touch marker', 'require("node:fs").writeFileSync("marker.txt", "ok")');

    const results = await runSetupSteps([failing, following], instanceDir, noopLog);

    expect(results.map((result) => result.ok)).toEqual([false, true]);
    expect(await fileExists(join(instanceDir, 'marker.txt'))).toBe(true);
  });
});
