import { join } from 'node:path';
import { execa } from 'execa';
import { fileExists } from './fs.js';

export type SetupStep = {
  title: string;
  command: string;
  args: string[];
};

export type SetupResult = {
  step: SetupStep;
  ok: boolean;
  error?: string;
};

const MISE_CONFIGS = ['mise.toml', '.mise.toml'];

const LOCKFILE_STEPS: Array<[string, SetupStep]> = [
  ['pnpm-lock.yaml', { title: 'pnpm install', command: 'pnpm', args: ['install'] }],
  ['yarn.lock', { title: 'yarn install', command: 'yarn', args: ['install'] }],
  ['package-lock.json', { title: 'npm install', command: 'npm', args: ['install'] }],
  ['bun.lockb', { title: 'bun install', command: 'bun', args: ['install'] }],
];

export const detectSetupSteps = async (instanceDir: string): Promise<SetupStep[]> => {
  const steps: SetupStep[] = [];
  const miseChecks = await Promise.all(MISE_CONFIGS.map((file) => fileExists(join(instanceDir, file))));
  if (miseChecks.some(Boolean)) {
    steps.push({ title: 'mise trust', command: 'mise', args: ['trust'] });
    steps.push({ title: 'mise install', command: 'mise', args: ['install'] });
  }
  for (const [lockfile, step] of LOCKFILE_STEPS) {
    if (await fileExists(join(instanceDir, lockfile))) {
      steps.push(step);
      break;
    }
  }
  return steps;
};

export const runSetupSteps = async (
  steps: SetupStep[],
  cwd: string,
  log: (line: string) => void = (line) => console.error(line),
): Promise<SetupResult[]> => {
  const results: SetupResult[] = [];
  for (const step of steps) {
    log(`→ ${step.title}`);
    try {
      await execa(step.command, step.args, {
        cwd,
        stdin: 'ignore',
        stdout: process.stderr,
        stderr: process.stderr,
      });
      results.push({ step, ok: true });
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      results.push({ step, ok: false, error: message });
      log(`✗ ${step.title} failed: ${message}`);
    }
  }
  return results;
};
