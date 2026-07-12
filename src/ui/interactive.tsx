import { render } from 'ink';
import { listInstances } from '../instances.js';
import { removeInstance } from '../removal.js';
import { openShell } from '../shell.js';
import { InstanceList } from './InstanceList.js';

export const runInteractiveList = async (): Promise<void> => {
  const instances = await listInstances();
  if (instances.length === 0) {
    console.log('No instances. Run `sidestep create` to make one.');
    return;
  }
  let openPath: string | null = null;
  const { waitUntilExit } = render(
    <InstanceList
      instances={instances}
      remove={removeInstance}
      onOpen={(path) => {
        openPath = path;
      }}
    />,
  );
  await waitUntilExit();
  if (openPath !== null) await openShell(openPath);
};
