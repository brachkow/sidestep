import { type Instance, listInstances } from '../instances.js';
import { previewRemoval, removeInstance } from '../removal.js';
import { confirm } from './confirm.js';

type CleanOptions = { force?: boolean; yes?: boolean };

const plural = (count: number): string => (count === 1 ? 'instance' : 'instances');

export const cleanCommand = async (options: CleanOptions): Promise<void> => {
  const instances = await listInstances();
  if (instances.length === 0) {
    console.error('No instances to remove.');
    return;
  }
  const previews = await Promise.all(
    instances.map(async (instance) => ({ instance, outcome: await previewRemoval(instance, options) })),
  );
  const removable = previews.filter((preview) => preview.outcome === 'removed').map(({ instance }) => instance);
  const dirty = previews.filter((preview) => preview.outcome === 'dirty').map(({ instance }) => instance);
  for (const instance of removable) console.error(`Would move "${instance.name}" to Trash.`);
  for (const instance of dirty) console.error(`Would skip "${instance.name}" — uncommitted changes (use --force).`);
  if (removable.length === 0) {
    console.error('Nothing to remove.');
    return;
  }
  const confirmed = options.yes || (await confirm(`Move ${removable.length} ${plural(removable.length)} to Trash?`));
  if (!confirmed) {
    console.error('Aborted — nothing was removed.');
    return;
  }
  await removeAll(removable, options);
};

const removeAll = async (instances: Instance[], options: CleanOptions): Promise<void> => {
  for (const instance of instances) {
    const outcome = await removeInstance(instance, options);
    const report = {
      removed: () => console.error(`Moved "${instance.name}" to Trash.`),
      dirty: () => console.error(`Skipped "${instance.name}" — uncommitted changes (use --force).`),
    };
    report[outcome]();
  }
};
