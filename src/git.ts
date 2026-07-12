import { join } from 'node:path';
import { execa } from 'execa';
import { fileExists } from './fs.js';

export const createBranch = async (dir: string, branch: string): Promise<boolean> => {
  if (!(await fileExists(join(dir, '.git')))) return false;
  await execa('git', ['switch', '-c', branch], { cwd: dir });
  return true;
};

export const hasUncommittedChanges = async (dir: string): Promise<boolean> => {
  if (!(await fileExists(join(dir, '.git')))) return false;
  try {
    const { stdout } = await execa('git', ['status', '--porcelain'], { cwd: dir });
    return stdout.trim() !== '';
  } catch {
    return true;
  }
};
