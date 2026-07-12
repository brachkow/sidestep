import dayjs from 'dayjs';
import { listInstances } from '../instances.js';
import { runInteractiveList } from '../ui/interactive.js';

export const listCommand = async (options: { interactive?: boolean }): Promise<void> => {
  if (options.interactive) {
    if (!process.stdout.isTTY) {
      console.error('--interactive requires a TTY.');
      process.exitCode = 1;
      return;
    }
    await runInteractiveList();
    return;
  }
  const instances = await listInstances();
  if (instances.length === 0) {
    console.log('No instances. Run `sidestep create` to make one.');
    return;
  }
  for (const instance of instances) {
    console.log(`${instance.name}\t${dayjs(instance.createdAt).format('YYYY-MM-DD HH:mm')}\t${instance.path}`);
  }
};
