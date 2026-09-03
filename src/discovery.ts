import { readFile } from 'node:fs/promises';
import { join } from 'node:path';
import { execa } from 'execa';
import { fileExists } from './fs.js';

export type SetupStep = {
  title: string;
  command: string;
  args: string[];
  shell?: boolean;
};

export type SetupResult = {
  step: SetupStep;
  ok: boolean;
  error?: string;
};

export const SETUP_FILE = '.sidestepsetup';

const MISE_CONFIGS = ['mise.toml', '.mise.toml'];

const setupStep = (command: string, ...args: string[]): SetupStep => ({
  title: [command, ...args].join(' '),
  command,
  args,
});

// One install per ecosystem: within an ecosystem the first marker found wins, across ecosystems
// every match runs, so a repo with a Python backend and a JS frontend installs both.
const ECOSYSTEMS: Array<Array<[string, SetupStep]>> = [
  [
    ['pnpm-lock.yaml', setupStep('pnpm', 'install')],
    ['yarn.lock', setupStep('yarn', 'install')],
    ['package-lock.json', setupStep('npm', 'install')],
    ['bun.lock', setupStep('bun', 'install')],
    ['bun.lockb', setupStep('bun', 'install')],
    ['deno.lock', setupStep('deno', 'install')],
  ],
  [
    ['uv.lock', setupStep('uv', 'sync')],
    ['poetry.lock', setupStep('poetry', 'install')],
    ['pdm.lock', setupStep('pdm', 'install')],
    ['Pipfile.lock', setupStep('pipenv', 'sync', '--dev')],
  ],
  [['Gemfile.lock', setupStep('bundle', 'install')]],
  [['Cargo.lock', setupStep('cargo', 'fetch')]],
  [['go.mod', setupStep('go', 'mod', 'download')]],
  [['composer.lock', setupStep('composer', 'install')]],
  [['mix.lock', setupStep('mix', 'deps.get')]],
  [['pubspec.lock', setupStep('dart', 'pub', 'get')]],
  [['Package.resolved', setupStep('swift', 'package', 'resolve')]],
];

const readCustomSteps = async (instanceDir: string): Promise<SetupStep[] | undefined> => {
  let contents: string;
  try {
    contents = await readFile(join(instanceDir, SETUP_FILE), 'utf8');
  } catch {
    return undefined;
  }
  return contents
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line !== '' && !line.startsWith('#'))
    .map((line) => ({ title: line, command: line, args: [], shell: true }));
};

export const detectSetupSteps = async (instanceDir: string): Promise<SetupStep[]> => {
  const custom = await readCustomSteps(instanceDir);
  if (custom) return custom;
  const steps: SetupStep[] = [];
  const miseChecks = await Promise.all(MISE_CONFIGS.map((file) => fileExists(join(instanceDir, file))));
  if (miseChecks.some(Boolean)) {
    steps.push({ title: 'mise trust', command: 'mise', args: ['trust'] });
    steps.push({ title: 'mise install', command: 'mise', args: ['install'] });
  }
  for (const ecosystem of ECOSYSTEMS) {
    for (const [marker, ecosystemStep] of ecosystem) {
      if (await fileExists(join(instanceDir, marker))) {
        steps.push(ecosystemStep);
        break;
      }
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
        shell: step.shell ?? false,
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
