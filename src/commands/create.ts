import { createInstance } from '../create.js';
import { isInsideHerdr, openHerdrWorkspace } from '../herdr.js';
import { createProgressBar } from '../progress.js';
import { openShell } from '../shell.js';

export const createCommand = async (branch: string | undefined, options: { worktree?: boolean }): Promise<void> => {
  const progressBar = process.stderr.isTTY ? createProgressBar((text) => process.stderr.write(text)) : undefined;
  try {
    const result = await createInstance(process.cwd(), {
      branch,
      worktree: options.worktree,
      onCopyProgress: progressBar?.update,
    });
    const failed = result.setupResults.filter((setupResult) => !setupResult.ok);
    if (failed.length > 0) {
      console.error(`${failed.length} setup step(s) failed — instance kept, fix manually.`);
    }
    console.log(result.path);
    const openedWorkspace = isInsideHerdr() ? await openHerdrWorkspace(result.shortName, result.path) : false;
    if (isInsideHerdr() && !openedWorkspace) console.error('Could not open herdr workspace.');
    if (!openedWorkspace && process.stdout.isTTY) await openShell(result.path);
  } catch (error) {
    progressBar?.clear();
    console.error(error instanceof Error ? error.message : String(error));
    process.exitCode = 1;
  }
};