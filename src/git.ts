import { join } from 'node:path';
import { execa } from 'execa';
import { fileExists } from './fs.js';

const branchExists = async (dir: string, branch: string): Promise<boolean> => {
  const { exitCode } = await execa('git', ['show-ref', '--verify', '--quiet', `refs/heads/${branch}`], {
    cwd: dir,
    reject: false,
  });
  return exitCode === 0;
};

const resolveBaseBranch = async (dir: string): Promise<string | null> => {
  if (await branchExists(dir, 'main')) return 'main';
  if (await branchExists(dir, 'master')) return 'master';
  return null;
};

export const createBranch = async (dir: string, branch: string): Promise<boolean> => {
  if (!(await fileExists(join(dir, '.git')))) return false;
  const base = await resolveBaseBranch(dir);
  const args = base ? ['switch', '-c', branch, base] : ['switch', '-c', branch];
  await execa('git', args, { cwd: dir });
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
