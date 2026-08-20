import { render } from 'ink-testing-library';
import { describe, expect, it, vi } from 'vitest';
import type { Instance } from '../instances.js';
import { type CleanCandidate, CleanSelection } from './CleanSelection.js';

const ARROW_DOWN = '\x1b[B';
const ENTER = '\r';
const ESCAPE = '\x1b';
const SPACE = ' ';

const instance = (name: string): Instance => ({
  name,
  path: `/home/.sidestep/${name}`,
  createdAt: new Date('2026-07-01T10:00:00'),
});

const candidates: CleanCandidate[] = [
  { instance: instance('brave-otter'), dirty: false },
  { instance: instance('calm-fox'), dirty: true },
];

type Stdin = { write: (input: string) => void };

const press = async (stdin: Stdin, input: string) => {
  stdin.write(input);
  await new Promise((resolve) => setTimeout(resolve, 20));
};

const setup = (preselectDirty = false) => {
  const onConfirm = vi.fn();
  const onCancel = vi.fn();
  const ui = render(
    <CleanSelection
      candidates={candidates}
      preselectDirty={preselectDirty}
      onConfirm={onConfirm}
      onCancel={onCancel}
    />,
  );
  return { ...ui, onConfirm, onCancel };
};

describe('CleanSelection', () => {
  it('checks clean instances and leaves dirty ones unchecked', () => {
    const { lastFrame } = setup();

    expect(lastFrame()).toContain('[x] brave-otter');
    expect(lastFrame()).toContain('[ ] calm-fox');
  });

  it('marks instances with uncommitted changes', () => {
    const { lastFrame } = setup();

    expect(lastFrame()).toContain('uncommitted changes');
  });

  it('checks dirty instances too when they are preselected', () => {
    const { lastFrame } = setup(true);

    expect(lastFrame()).toContain('[x] calm-fox');
  });

  it('unchecks the highlighted instance on space', async () => {
    const { stdin, lastFrame } = setup();

    await press(stdin, SPACE);

    expect(lastFrame()).toContain('[ ] brave-otter');
  });

  it('checks a dirty instance on space', async () => {
    const { stdin, lastFrame } = setup();

    await press(stdin, ARROW_DOWN);
    await press(stdin, SPACE);

    expect(lastFrame()).toContain('[x] calm-fox');
  });

  it('confirms only the checked instances', async () => {
    const { stdin, onConfirm } = setup();

    await press(stdin, ENTER);

    expect(onConfirm).toHaveBeenCalledWith([candidates[0]]);
  });

  it('confirms an empty selection when everything is unchecked', async () => {
    const { stdin, onConfirm } = setup();

    await press(stdin, SPACE);
    await press(stdin, ENTER);

    expect(onConfirm).toHaveBeenCalledWith([]);
  });

  it('checks every instance with a', async () => {
    const { stdin, onConfirm } = setup();

    await press(stdin, 'a');
    await press(stdin, ENTER);

    expect(onConfirm).toHaveBeenCalledWith(candidates);
  });

  it('unchecks every instance with a second a', async () => {
    const { stdin, onConfirm } = setup();

    await press(stdin, 'a');
    await press(stdin, 'a');
    await press(stdin, ENTER);

    expect(onConfirm).toHaveBeenCalledWith([]);
  });

  it('shows how many instances the selection would remove', async () => {
    const { stdin, lastFrame } = setup();

    await press(stdin, 'a');

    expect(lastFrame()).toContain('remove 2 instances');
  });

  it('cancels on escape', async () => {
    const { stdin, onCancel, onConfirm } = setup();

    await press(stdin, ESCAPE);

    expect(onCancel).toHaveBeenCalled();
    expect(onConfirm).not.toHaveBeenCalled();
  });

  it('cancels on q', async () => {
    const { stdin, onCancel } = setup();

    await press(stdin, 'q');

    expect(onCancel).toHaveBeenCalled();
  });
});
