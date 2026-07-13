import { describe, expect, it } from 'vitest';
import { createProgressBar } from './progress.js';

const CLEAR_LINE = '\r\x1b[2K';

const setup = (redrawIntervalMs = 0) => {
  const writes: string[] = [];
  let time = 0;
  const bar = createProgressBar((text) => writes.push(text), { now: () => time, redrawIntervalMs });
  return { writes, bar, tick: (ms: number) => (time += ms) };
};

describe('createProgressBar', () => {
  it('draws a bar with percent and file counts', () => {
    const { writes, bar } = setup();

    bar.update(5, 10);

    expect(writes).toEqual([`${CLEAR_LINE}[██████████░░░░░░░░░░] 50% (5/10 files)`]);
  });

  it('throttles redraws within the interval', () => {
    const { writes, bar, tick } = setup(80);

    bar.update(1, 10);
    tick(40);
    bar.update(2, 10);
    tick(40);
    bar.update(3, 10);

    expect(writes).toHaveLength(2);
    expect(writes[1]).toContain('(3/10 files)');
  });

  it('clears the bar when the copy completes, even within the throttle interval', () => {
    const { writes, bar } = setup(80);

    bar.update(1, 10);
    bar.update(10, 10);

    expect(writes.at(-1)).toBe(CLEAR_LINE);
  });

  it('draws nothing when there are no files', () => {
    const { writes, bar } = setup();

    bar.update(0, 0);

    expect(writes).toEqual([]);
  });

  it('clear removes a drawn bar and is a no-op otherwise', () => {
    const { writes, bar } = setup();

    bar.clear();
    bar.update(1, 10);
    bar.clear();
    bar.clear();

    expect(writes).toHaveLength(2);
    expect(writes.at(-1)).toBe(CLEAR_LINE);
  });
});
