import { copyFile, mkdir, readdir, readlink, symlink } from 'node:fs/promises';
import { join, relative } from 'node:path';
import { type IgnoreMatcher, loadIgnoreMatcher } from './ignore.js';

const COPY_CONCURRENCY = 16;

export type CopyProgress = (copied: number, total: number) => void;

type FileTask = { source: string; destination: string; isSymlink: boolean };

type CopyPlan = { directories: string[]; files: FileTask[] };

type Walk = { root: string; plan: CopyPlan; ignores: IgnoreMatcher };

const collectEntries = async (walk: Walk, source: string, destination: string): Promise<void> => {
  const entries = await readdir(source, { withFileTypes: true });
  const subdirectories: Array<[string, string]> = [];
  for (const entry of entries) {
    const sourcePath = join(source, entry.name);
    const isDirectory = entry.isDirectory();
    if (walk.ignores(relative(walk.root, sourcePath), isDirectory)) continue;
    const destinationPath = join(destination, entry.name);
    if (isDirectory) {
      walk.plan.directories.push(destinationPath);
      subdirectories.push([sourcePath, destinationPath]);
      continue;
    }
    walk.plan.files.push({ source: sourcePath, destination: destinationPath, isSymlink: entry.isSymbolicLink() });
  }
  await Promise.all(subdirectories.map(([from, to]) => collectEntries(walk, from, to)));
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
  const ignores = await loadIgnoreMatcher(root);
  await collectEntries({ root, plan, ignores }, root, destination);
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
