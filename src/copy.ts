import { copyFile, mkdir, readdir, readlink, symlink } from 'node:fs/promises';
import { join } from 'node:path';
import { SIDESTEP_DIR } from './instances.js';

const DEPENDENCY_DIRS = new Set(['node_modules']);

export type CopyProgress = (copied: number, total: number) => void;

type FileTask = { source: string; destination: string; isSymlink: boolean };

type CopyPlan = { directories: string[]; files: FileTask[] };

const shouldSkip = (name: string, topLevel: boolean): boolean =>
  DEPENDENCY_DIRS.has(name) || (topLevel && name === SIDESTEP_DIR);

const collectEntries = async (source: string, destination: string, plan: CopyPlan, topLevel = false): Promise<void> => {
  const entries = await readdir(source, { withFileTypes: true });
  for (const entry of entries) {
    if (shouldSkip(entry.name, topLevel)) continue;
    const sourcePath = join(source, entry.name);
    const destinationPath = join(destination, entry.name);
    if (entry.isDirectory()) {
      plan.directories.push(destinationPath);
      await collectEntries(sourcePath, destinationPath, plan);
      continue;
    }
    plan.files.push({ source: sourcePath, destination: destinationPath, isSymlink: entry.isSymbolicLink() });
  }
};

export const copyProject = async (root: string, destination: string, onProgress?: CopyProgress): Promise<number> => {
  const plan: CopyPlan = { directories: [destination], files: [] };
  await collectEntries(root, destination, plan, true);
  for (const directory of plan.directories) {
    await mkdir(directory, { recursive: true });
  }
  const total = plan.files.length;
  onProgress?.(0, total);
  let copied = 0;
  for (const file of plan.files) {
    if (file.isSymlink) {
      await symlink(await readlink(file.source), file.destination);
    } else {
      await copyFile(file.source, file.destination);
    }
    copied += 1;
    onProgress?.(copied, total);
  }
  return total;
};
