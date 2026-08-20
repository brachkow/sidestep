import { listInstances } from '../instances.js';
import { previewRemoval, removeInstance } from '../removal.js';
import type { CleanCandidate } from '../ui/CleanSelection.js';
import { selectInstancesToClean } from '../ui/clean.js';

type CleanOptions = { force?: boolean; yes?: boolean };

const isInteractive = (): boolean => Boolean(process.stdin.isTTY && process.stdout.isTTY);

const reportPlan = (candidates: CleanCandidate[], force: boolean): CleanCandidate[] => {
  const removable = candidates.filter((candidate) => force || !candidate.dirty);
  for (const { instance } of removable) console.error(`Would move "${instance.name}" to Trash.`);
  for (const { instance } of candidates.filter((candidate) => !force && candidate.dirty)) {
    console.error(`Would skip "${instance.name}" — uncommitted changes (use --force).`);
  }
  return removable;
};

const removeAll = async (candidates: CleanCandidate[]): Promise<void> => {
  for (const { instance, dirty } of candidates) {
    const outcome = await removeInstance(instance, { force: dirty });
    const report = {
      removed: () => console.error(`Moved "${instance.name}" to Trash.`),
      dirty: () => console.error(`Skipped "${instance.name}" — uncommitted changes (use --force).`),
    };
    report[outcome]();
  }
};

const chooseCandidates = async (
  candidates: CleanCandidate[],
  options: CleanOptions,
): Promise<CleanCandidate[] | null> => {
  if (options.yes) return reportPlan(candidates, Boolean(options.force));
  if (!isInteractive()) {
    reportPlan(candidates, Boolean(options.force));
    return null;
  }
  return selectInstancesToClean(candidates, Boolean(options.force));
};

export const cleanCommand = async (options: CleanOptions): Promise<void> => {
  const instances = await listInstances();
  if (instances.length === 0) {
    console.error('No instances to remove.');
    return;
  }
  const candidates = await Promise.all(
    instances.map(async (instance) => ({ instance, dirty: (await previewRemoval(instance)) === 'dirty' })),
  );
  const selected = await chooseCandidates(candidates, options);
  if (selected === null) {
    console.error('Aborted — nothing was removed.');
    return;
  }
  if (selected.length === 0) {
    console.error('Nothing to remove.');
    return;
  }
  await removeAll(selected);
};
