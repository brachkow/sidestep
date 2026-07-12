import { basename } from 'node:path';
import { execa } from 'execa';

const sanitize = (value: string): string =>
  value
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');

export const projectName = async (root: string): Promise<string> => {
  try {
    const { stdout } = await execa('git', ['remote', 'get-url', 'origin'], { cwd: root });
    const fromRemote = sanitize(basename(stdout.trim()).replace(/\.git$/, ''));
    if (fromRemote !== '') return fromRemote;
  } catch {}
  return sanitize(basename(root));
};
