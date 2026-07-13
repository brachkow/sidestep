import { mkdir } from 'node:fs/promises';
import { join } from 'node:path';
import { kebabCase } from 'es-toolkit/compat';
import { copyProject } from './copy.js';
import { detectSetupSteps, runSetupSteps, type SetupResult } from './discovery.js';
import { createBranch } from './git.js';
import { isInsideInstance, listInstances, sidestepHome } from './instances.js';
import { generateName } from './names.js';
import { projectName } from './project-name.js';

export type CreateOptions = {
  branch?: string;
  log?: (line: string) => void;
};

export type CreateResult = {
  name: string;
  shortName: string;
  path: string;
  branchCreated: boolean;
  setupResults: SetupResult[];
};

export const createInstance = async (root: string, options: CreateOptions = {}): Promise<CreateResult> => {
  const log = options.log ?? ((line: string) => console.error(line));
  const branch = options.branch ? kebabCase(options.branch) : undefined;
  if (isInsideInstance(root)) {
    throw new Error('Refusing to create an instance from inside a sidestep instance.');
  }
  await mkdir(sidestepHome(), { recursive: true });
  const existing = new Set((await listInstances()).map((instance) => instance.name));
  const { name, shortName } = generateName(existing, { prefix: await projectName(root), base: branch });
  const path = join(sidestepHome(), name);
  log(`Copying project → ${path}`);
  await copyProject(root, path);
  let branchCreated = false;
  if (branch) {
    try {
      branchCreated = await createBranch(path, branch);
      const report = branchCreated
        ? `Created and checked out branch "${branch}"`
        : `Skipped branch "${branch}" — not a git repository`;
      log(report);
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      log(`✗ branch "${branch}" failed: ${message}`);
    }
  }
  const steps = await detectSetupSteps(path);
  const setupResults = await runSetupSteps(steps, path, log);
  return { name, shortName, path, branchCreated, setupResults };
};
