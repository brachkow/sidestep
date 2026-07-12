import { render } from 'ink-testing-library';
import { describe, expect, it, vi } from 'vitest';
import type { Instance } from '../instances.js';
import type { RemoveOutcome } from '../removal.js';
import { InstanceList } from './InstanceList.js';

const ARROW_DOWN = '[B';
const ARROW_RIGHT = '[C';
const ENTER = '\r';

const instances: Instance[] = [
  { name: 'brave-otter', path: '/projects/app/.sidestep/brave-otter', createdAt: new Date('2026-07-01T10:00:00') },
  { name: 'calm-fox', path: '/projects/app/.sidestep/calm-fox', createdAt: new Date('2026-07-02T11:00:00') },
];

type Stdin = { write: (input: string) => void };

const press = async (stdin: Stdin, input: string) => {
  stdin.write(input);
  await new Promise((resolve) => setTimeout(resolve, 20));
};

const setup = (outcome: RemoveOutcome = 'removed') => {
  const remove = vi.fn(async () => outcome);
  const onOpen = vi.fn();
  const ui = render(<InstanceList instances={instances} remove={remove} onOpen={onOpen} />);
  return { ...ui, remove, onOpen };
};

describe('InstanceList', () => {
  it('renders every instance with its path', () => {
    const { lastFrame } = setup();

    expect(lastFrame()).toContain('brave-otter');
    expect(lastFrame()).toContain('calm-fox');
    expect(lastFrame()).toContain('/projects/app/.sidestep/brave-otter');
  });

  it('shows open and remove actions after pressing enter', async () => {
    const { stdin, lastFrame } = setup();

    await press(stdin, ENTER);

    expect(lastFrame()).toContain('open');
    expect(lastFrame()).toContain('remove');
  });

  it('opens the selected instance', async () => {
    const { stdin, onOpen } = setup();

    await press(stdin, ARROW_DOWN);
    await press(stdin, ENTER);
    await press(stdin, ENTER);

    expect(onOpen).toHaveBeenCalledWith('/projects/app/.sidestep/calm-fox');
  });

  it('removes the selected instance and drops it from the list', async () => {
    const { stdin, remove, lastFrame } = setup();

    await press(stdin, ENTER);
    await press(stdin, ARROW_RIGHT);
    await press(stdin, ENTER);

    await vi.waitFor(() => {
      expect(remove).toHaveBeenCalledWith(instances[0], { force: false });
      expect(lastFrame()).not.toContain('/projects/app/.sidestep/brave-otter');
      expect(lastFrame()).toContain('Moved "brave-otter" to Trash.');
    });
  });

  it('asks for confirmation when the instance is dirty', async () => {
    const { stdin, lastFrame } = setup('dirty');

    await press(stdin, ENTER);
    await press(stdin, ARROW_RIGHT);
    await press(stdin, ENTER);

    await vi.waitFor(() => {
      expect(lastFrame()).toContain('uncommitted changes');
      expect(lastFrame()).toContain('(y/n)');
    });
  });

  it('force-removes after confirming', async () => {
    const { stdin, remove } = setup('dirty');

    await press(stdin, ENTER);
    await press(stdin, ARROW_RIGHT);
    await press(stdin, ENTER);
    await vi.waitFor(() => expect(remove).toHaveBeenCalledWith(instances[0], { force: false }));

    await press(stdin, 'y');

    await vi.waitFor(() => expect(remove).toHaveBeenCalledWith(instances[0], { force: true }));
  });

  it('keeps the instance after declining the force prompt', async () => {
    const { stdin, remove, lastFrame } = setup('dirty');

    await press(stdin, ENTER);
    await press(stdin, ARROW_RIGHT);
    await press(stdin, ENTER);
    await vi.waitFor(() => expect(lastFrame()).toContain('(y/n)'));

    await press(stdin, 'n');

    await vi.waitFor(() => expect(lastFrame()).not.toContain('(y/n)'));
    expect(remove).toHaveBeenCalledTimes(1);
    expect(lastFrame()).toContain('brave-otter');
  });
});
