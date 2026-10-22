import { rmdir } from 'node:fs/promises';
import { dirname } from 'node:path';
import trash from 'trash';
import { hasUncommittedChanges, pruneWorktrees, worktreeParent } from './git.js';
import { type Instance, sidestepHome } from './instances.js';

export type RemoveOutcome = 'removed' | 'dirty';

export type RemoveOptions = {
  force?: boolean;
};

// rmdir only succeeds on an empty dir, so a project dir that still holds instances stays
const removeEmptyProjectDir = async (instancePath: string): Promise<void> => {
  const projectDir = dirname(instancePath);
  if (dirname(projectDir) !== sidestepHome()) return;
  await rmdir(projectDir).catch(() => {});
};

export const previewRemoval = async (instance: Instance, options: RemoveOptions = {}): Promise<RemoveOutcome> => {
  if (!options.force && (await hasUncommittedChanges(instance.path))) return 'dirty';
  return 'removed';
};

export const removeInstance = async (instance: Instance, options: RemoveOptions = {}): Promise<RemoveOutcome> => {
  if ((await previewRemoval(instance, options)) === 'dirty') return 'dirty';
  const parentRepo = await worktreeParent(instance.path);
  await trash(instance.path);
  await removeEmptyProjectDir(instance.path);
  if (parentRepo) await pruneWorktrees(parentRepo);
  return 'removed';
};
