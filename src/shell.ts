import { execa } from 'execa';

export const openShell = async (dir: string): Promise<void> => {
  const shell = process.env.SHELL ?? '/bin/sh';
  await execa(shell, [], { cwd: dir, stdio: 'inherit', reject: false });
};
