import trash from 'trash';
import { hasUncommittedChanges, pruneWorktrees, worktreeParent } from './git.js';
import type { Instance } from './instances.js';

export type RemoveOutcome = 'removed' | 'dirty';

export type RemoveOptions = {
  force?: boolean;
};

export const previewRemoval = async (instance: Instance, options: RemoveOptions = {}): Promise<RemoveOutcome> => {
  if (!options.force && (await hasUncommittedChanges(instance.path))) return 'dirty';
  return 'removed';
};

export const removeInstance = async (instance: Instance, options: RemoveOptions = {}): Promise<RemoveOutcome> => {
  if ((await previewRemoval(instance, options)) === 'dirty') return 'dirty';
  const parentRepo = await worktreeParent(instance.path);
  await trash(instance.path);
  if (parentRepo) await pruneWorktrees(parentRepo);
  return 'removed';
};
