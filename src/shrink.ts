import { readdir } from 'node:fs/promises';
import { join, relative } from 'node:path';
import { execa } from 'execa';
import prettyBytes from 'pretty-bytes';
import type { Instance } from './instances.js';
import { moveToTrash } from './trash.js';

export const SHRINK_DIRS = new Set([
  'node_modules',
  '.wrangler',
  '.venv',
  'venv',
  'target',
  'Pods',
  '.gradle',
  '.dart_tool',
  '_build',
  '.stack-work',
  '.terraform',
]);

const SKIPPED_DIRS = new Set(['.git']);

export type ShrinkTarget = { instance: Instance; path: string; bytes: number };

export type ShrinkResult = { targets: ShrinkTarget[]; bytes: number };

export type ShrinkOptions = { log?: (line: string) => void };

const collectPaths = async (dir: string, found: string[]): Promise<void> => {
  const entries = await readdir(dir, { withFileTypes: true }).catch(() => []);
  const subdirectories: string[] = [];
  for (const entry of entries) {
    if (!entry.isDirectory()) continue;
    if (SKIPPED_DIRS.has(entry.name)) continue;
    const path = join(dir, entry.name);
    if (SHRINK_DIRS.has(entry.name)) {
      found.push(path);
      continue;
    }
    subdirectories.push(path);
  }
  await Promise.all(subdirectories.map((subdirectory) => collectPaths(subdirectory, found)));
};

const diskUsage = async (paths: string[]): Promise<Map<string, number>> => {
  const sizes = new Map(paths.map((path) => [path, 0]));
  if (paths.length === 0) return sizes;
  const { stdout } = await execa('du', ['-sk', ...paths], { reject: false });
  for (const line of stdout.split('\n')) {
    const [kilobytes, ...rest] = line.split('\t');
    const path = rest.join('\t');
    if (!sizes.has(path)) continue;
    sizes.set(path, Number(kilobytes) * 1024);
  }
  return sizes;
};

export const findShrinkTargets = async (instances: Instance[]): Promise<ShrinkTarget[]> => {
  const found = await Promise.all(
    instances.map(async (instance) => {
      const paths: string[] = [];
      await collectPaths(instance.path, paths);
      return { instance, paths };
    }),
  );
  const sizes = await diskUsage(found.flatMap(({ paths }) => paths));
  return found.flatMap(({ instance, paths }) =>
    paths.map((path) => ({ instance, path, bytes: sizes.get(path) ?? 0 })),
  );
};

export const describeTarget = (target: ShrinkTarget): string =>
  `${target.instance.name}/${relative(target.instance.path, target.path)} (${prettyBytes(target.bytes)})`;

export const shrinkInstances = async (instances: Instance[], options: ShrinkOptions = {}): Promise<ShrinkResult> => {
  const log = options.log ?? ((line: string) => console.error(line));
  const targets = await findShrinkTargets(instances);
  if (targets.length === 0) return { targets, bytes: 0 };
  for (const target of targets) log(`Moving ${describeTarget(target)} to Trash`);
  await moveToTrash(targets.map((target) => target.path));
  return { targets, bytes: targets.reduce((total, target) => total + target.bytes, 0) };
};
