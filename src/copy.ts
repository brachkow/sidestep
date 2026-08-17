import { copyFile, mkdir, readdir, readlink, symlink } from 'node:fs/promises';
import { join } from 'node:path';
import { SIDESTEP_DIR } from './instances.js';

const DEPENDENCY_DIRS = new Set(['node_modules']);
const COPY_CONCURRENCY = 16;

export type CopyProgress = (copied: number, total: number) => void;

type FileTask = { source: string; destination: string; isSymlink: boolean };

type CopyPlan = { directories: string[]; files: FileTask[] };

const shouldSkip = (name: string, topLevel: boolean): boolean =>
  DEPENDENCY_DIRS.has(name) || (topLevel && name === SIDESTEP_DIR);

const collectEntries = async (source: string, destination: string, plan: CopyPlan, topLevel = false): Promise<void> => {
  const entries = await readdir(source, { withFileTypes: true });
  const subdirectories: Array<[string, string]> = [];
  for (const entry of entries) {
    if (shouldSkip(entry.name, topLevel)) continue;
    const sourcePath = join(source, entry.name);
    const destinationPath = join(destination, entry.name);
    if (entry.isDirectory()) {
      plan.directories.push(destinationPath);
      subdirectories.push([sourcePath, destinationPath]);
      continue;
    }
    plan.files.push({ source: sourcePath, destination: destinationPath, isSymlink: entry.isSymbolicLink() });
  }
  await Promise.all(subdirectories.map(([from, to]) => collectEntries(from, to, plan)));
};

const copyFileTask = async (file: FileTask): Promise<void> => {
  if (file.isSymlink) {
    await symlink(await readlink(file.source), file.destination);
    return;
  }
  await copyFile(file.source, file.destination);
};

export const copyProject = async (root: string, destination: string, onProgress?: CopyProgress): Promise<number> => {
  const plan: CopyPlan = { directories: [destination], files: [] };
  await collectEntries(root, destination, plan, true);
  for (const directory of plan.directories) {
    await mkdir(directory, { recursive: true });
  }
  const total = plan.files.length;
  onProgress?.(0, total);
  let next = 0;
  let copied = 0;
  const worker = async () => {
    while (next < total) {
      await copyFileTask(plan.files[next++]!);
      copied += 1;
      onProgress?.(copied, total);
    }
  };
  await Promise.all(Array.from({ length: Math.min(COPY_CONCURRENCY, total) }, worker));
  return total;
};
