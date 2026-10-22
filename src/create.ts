import { mkdir } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { kebabCase } from 'es-toolkit/compat';
import { copyProject, type CopyProgress } from './copy.js';
import { detectSetupSteps, runSetupSteps, type SetupResult } from './discovery.js';
import { formatDuration } from './duration.js';
import { addWorktree, createBranch, hasUncommittedChanges, isGitRepo } from './git.js';
import { isInsideInstance, listInstances, sidestepHome } from './instances.js';
import { generateName } from './names.js';
import { projectName } from './project-name.js';

export type CreateOptions = {
  branch?: string;
  worktree?: boolean;
  log?: (line: string) => void;
  onCopyProgress?: CopyProgress;
};

export type CreateResult = {
  name: string;
  shortName: string;
  path: string;
  branchCreated: boolean;
  setupResults: SetupResult[];
};

const copyWithBranch = async (
  root: string,
  path: string,
  branch: string | undefined,
  log: (line: string) => void,
  onProgress?: CopyProgress,
): Promise<boolean> => {
  log(`Copying project → ${path}`);
  const started = performance.now();
  const fileCount = await copyProject(root, path, onProgress);
  const files = fileCount === 1 ? 'file' : 'files';
  log(`Copied ${fileCount} ${files} in ${formatDuration(performance.now() - started)}`);
  if (!branch) return false;
  try {
    const branchCreated = await createBranch(path, branch);
    const report = branchCreated
      ? `Created and checked out branch "${branch}"`
      : `Skipped branch "${branch}" — not a git repository`;
    log(report);
    return branchCreated;
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    log(`✗ branch "${branch}" failed: ${message}`);
    return false;
  }
};

const worktreeWithBranch = async (
  root: string,
  path: string,
  branch: string,
  log: (line: string) => void,
): Promise<boolean> => {
  log(`Adding worktree → ${path}`);
  await addWorktree(root, path, branch);
  log(`Created and checked out branch "${branch}"`);
  return true;
};

const resolveCopyBranch = async (
  root: string,
  branch: string | undefined,
  fallback: string,
  log: (line: string) => void,
): Promise<string | undefined> => {
  if (branch) return branch;
  if (!(await isGitRepo(root))) return undefined;
  if (await hasUncommittedChanges(root)) {
    log('Uncommitted changes — keeping the current branch');
    return undefined;
  }
  return fallback;
};

export const createInstance = async (root: string, options: CreateOptions = {}): Promise<CreateResult> => {
  const log = options.log ?? ((line: string) => console.error(line));
  const branch = options.branch ? kebabCase(options.branch) : undefined;
  if (isInsideInstance(root)) {
    throw new Error('Refusing to create an instance from inside a sidestep instance.');
  }
  if (options.worktree && !(await isGitRepo(root))) {
    throw new Error('--worktree requires a git repository.');
  }
  const existing = new Set((await listInstances()).map((instance) => instance.name));
  const { name, shortName } = generateName(existing, { prefix: await projectName(root), base: branch });
  const path = join(sidestepHome(), ...name.split('/'));
  await mkdir(dirname(path), { recursive: true });
  const branchCreated = options.worktree
    ? await worktreeWithBranch(root, path, branch ?? shortName, log)
    : await copyWithBranch(
        root,
        path,
        await resolveCopyBranch(root, branch, shortName, log),
        log,
        options.onCopyProgress,
      );
  const steps = await detectSetupSteps(path);
  const setupResults = await runSetupSteps(steps, path, log);
  return { name, shortName, path, branchCreated, setupResults };
};
