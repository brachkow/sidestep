import { listInstances } from '../instances.js';
import { removeInstance } from '../removal.js';

export const removeCommand = async (name: string, options: { force?: boolean }): Promise<void> => {
  const instances = await listInstances();
  const instance = instances.find((candidate) => candidate.name === name);
  if (!instance) {
    const available = instances.map((candidate) => candidate.name).join(', ') || 'none';
    console.error(`No instance named "${name}". Available: ${available}`);
    process.exitCode = 1;
    return;
  }
  const outcome = await removeInstance(instance, options);
  const report = {
    removed: () => console.error(`Moved "${name}" to Trash.`),
    dirty: () => {
      console.error(`"${name}" has uncommitted changes — pass --force to remove anyway.`);
      process.exitCode = 1;
    },
  };
  report[outcome]();
};
