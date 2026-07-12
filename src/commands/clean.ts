import { listInstances } from '../instances.js';
import { removeInstance } from '../removal.js';

export const cleanCommand = async (options: { force?: boolean }): Promise<void> => {
  const instances = await listInstances();
  if (instances.length === 0) {
    console.error('No instances to remove.');
    return;
  }
  for (const instance of instances) {
    const outcome = await removeInstance(instance, options);
    const report = {
      removed: () => console.error(`Moved "${instance.name}" to Trash.`),
      dirty: () => console.error(`Skipped "${instance.name}" — uncommitted changes (use --force).`),
    };
    report[outcome]();
  }
};
