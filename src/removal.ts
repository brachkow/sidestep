import trash from 'trash';
import { hasUncommittedChanges } from './git.js';
import type { Instance } from './instances.js';

export type RemoveOutcome = 'removed' | 'dirty';

export type RemoveOptions = {
  force?: boolean;
};

export const removeInstance = async (instance: Instance, options: RemoveOptions = {}): Promise<RemoveOutcome> => {
  if (!options.force && (await hasUncommittedChanges(instance.path))) return 'dirty';
  await trash(instance.path);
  return 'removed';
};
