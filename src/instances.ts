import { readdir, stat } from 'node:fs/promises';
import { homedir } from 'node:os';
import { join, sep } from 'node:path';
import { fileExists } from './fs.js';

export const SIDESTEP_DIR = '.sidestep';

export const sidestepHome = (): string => process.env.SIDESTEP_HOME ?? join(homedir(), SIDESTEP_DIR);

export type Instance = {
  name: string;
  path: string;
  createdAt: Date;
};

const visibleDirectories = async (dir: string): Promise<string[]> => {
  const entries = await readdir(dir, { withFileTypes: true }).catch(() => []);
  return entries.filter((entry) => entry.isDirectory() && !entry.name.startsWith('.')).map((entry) => entry.name);
};

// Instances live in <home>/<project>/<short-name>. Instances made before that layout sit directly
// in the home as <project>-<short-name>; they are told apart from project dirs by their own .git.
const instanceNamesIn = async (home: string, entry: string): Promise<string[]> => {
  if (await fileExists(join(home, entry, '.git'))) return [entry];
  return (await visibleDirectories(join(home, entry))).map((child) => `${entry}/${child}`);
};

export const listInstances = async (): Promise<Instance[]> => {
  const home = sidestepHome();
  const names = (await Promise.all((await visibleDirectories(home)).map((entry) => instanceNamesIn(home, entry)))).flat();
  const instances = await Promise.all(
    names.map(async (name) => {
      const path = join(home, ...name.split('/'));
      const stats = await stat(path);
      return { name, path, createdAt: stats.birthtime };
    }),
  );
  return instances.sort((a, b) => a.createdAt.getTime() - b.createdAt.getTime());
};

export const isInsideInstance = (dir: string): boolean =>
  dir.split(sep).includes(SIDESTEP_DIR) || dir === sidestepHome() || dir.startsWith(`${sidestepHome()}${sep}`);
