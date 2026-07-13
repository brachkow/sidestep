import { readFile, stat } from 'node:fs/promises';
import { join, sep } from 'node:path';
import { execa } from 'execa';
import { fileExists } from './fs.js';

export const isGitRepo = (dir: string): Promise<boolean> => fileExists(join(dir, '.git'));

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
  if (!(await isGitRepo(dir))) return false;
  const base = await resolveBaseBranch(dir);
  const args = base ? ['switch', '-c', branch, base] : ['switch', '-c', branch];
  await execa('git', args, { cwd: dir });
  return true;
};

export const addWorktree = async (root: string, path: string, branch: string): Promise<void> => {
  const base = await resolveBaseBranch(root);
  const args = ['worktree', 'add', '-b', branch, path, ...(base ? [base] : [])];
  await execa('git', args, { cwd: root });
};

export const worktreeParent = async (dir: string): Promise<string | null> => {
  const gitPath = join(dir, '.git');
  try {
    const stats = await stat(gitPath);
    if (!stats.isFile()) return null;
    const content = await readFile(gitPath, 'utf8');
    const gitdir = content.match(/^gitdir: (.*)$/m)?.[1]?.trim();
    if (!gitdir) return null;
    const marker = `${sep}.git${sep}worktrees${sep}`;
    const markerIndex = gitdir.lastIndexOf(marker);
    if (markerIndex === -1) return null;
    return gitdir.slice(0, markerIndex);
  } catch {
    return null;
  }
};

export const pruneWorktrees = async (repoRoot: string): Promise<void> => {
  await execa('git', ['worktree', 'prune'], { cwd: repoRoot, reject: false });
};

export const hasUncommittedChanges = async (dir: string): Promise<boolean> => {
  if (!(await isGitRepo(dir))) return false;
  try {
    const { stdout } = await execa('git', ['status', '--porcelain'], { cwd: dir });
    return stdout.trim() !== '';
  } catch {
    return true;
  }
};
