import { execa } from 'execa';
import trash from 'trash';

// On macOS the trash package spawns a helper binary that sits next to its module file, which does not
// exist inside a compiled binary. macOS ships its own trash command since 14, so that path is used instead.
export const moveToTrash = async (paths: string | string[]): Promise<void> => {
  if (process.platform === 'darwin') {
    await execa('/usr/bin/trash', [paths].flat());
    return;
  }
  await trash(paths);
};
