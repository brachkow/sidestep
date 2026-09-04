import { readdir, stat } from 'node:fs/promises';
import { homedir } from 'node:os';
import { join, sep } from 'node:path';

export const SIDESTEP_DIR = '.sidestep';

export const sidestepHome = (): string => process.env.SIDESTEP_HOME ?? join(homedir(), SIDESTEP_DIR);

export type Instance = {
  name: string;
  path: string;
  createdAt: Date;
};

export const listInstances = async (): Promise<Instance[]> => {
  const dir = sidestepHome();
  const entries = await readdir(dir, { withFileTypes: true }).catch(() => []);
  const instances = await Promise.all(
    entries
      .filter((entry) => entry.isDirectory() && !entry.name.startsWith('.'))
      .map(async (entry) => {
        const path = join(dir, entry.name);
        const stats = await stat(path);
        return { name: entry.name, path, createdAt: stats.birthtime };
      }),
  );
  return instances.sort((a, b) => a.createdAt.getTime() - b.createdAt.getTime());
};

export const isInsideInstance = (dir: string): boolean =>
  dir.split(sep).includes(SIDESTEP_DIR) || dir === sidestepHome() || dir.startsWith(`${sidestepHome()}${sep}`);
