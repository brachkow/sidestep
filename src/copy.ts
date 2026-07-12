import { cp, mkdir, readdir } from 'node:fs/promises';
import { basename, join } from 'node:path';
import { SIDESTEP_DIR } from './instances.js';

const DEPENDENCY_DIRS = new Set(['node_modules']);

const isCopyable = (source: string): boolean => !DEPENDENCY_DIRS.has(basename(source));

export const copyProject = async (root: string, destination: string): Promise<void> => {
  await mkdir(destination, { recursive: true });
  const entries = await readdir(root, { withFileTypes: true });
  for (const entry of entries) {
    if (entry.name === SIDESTEP_DIR || DEPENDENCY_DIRS.has(entry.name)) continue;
    await cp(join(root, entry.name), join(destination, entry.name), {
      recursive: true,
      verbatimSymlinks: true,
      filter: isCopyable,
    });
  }
};
