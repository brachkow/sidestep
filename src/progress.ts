const BAR_WIDTH = 20;
const REDRAW_INTERVAL_MS = 80;
const CLEAR_LINE = '\r\x1b[2K';

export type ProgressBar = {
  update: (copied: number, total: number) => void;
  clear: () => void;
};

export type ProgressBarOptions = {
  now?: () => number;
  redrawIntervalMs?: number;
};

const renderBar = (copied: number, total: number): string => {
  const ratio = copied / total;
  const filled = Math.round(BAR_WIDTH * ratio);
  const percent = Math.floor(ratio * 100);
  return `[${'█'.repeat(filled)}${'░'.repeat(BAR_WIDTH - filled)}] ${percent}% (${copied}/${total} files)`;
};

export const createProgressBar = (
  write: (text: string) => void,
  { now = () => performance.now(), redrawIntervalMs = REDRAW_INTERVAL_MS }: ProgressBarOptions = {},
): ProgressBar => {
  let lastDrawnAt = -Infinity;
  let drawn = false;
  const clear = () => {
    if (!drawn) return;
    write(CLEAR_LINE);
    drawn = false;
  };
  const update = (copied: number, total: number) => {
    if (total === 0 || copied >= total) {
      clear();
      return;
    }
    const time = now();
    if (time - lastDrawnAt < redrawIntervalMs) return;
    lastDrawnAt = time;
    write(`${CLEAR_LINE}${renderBar(copied, total)}`);
    drawn = true;
  };
  return { update, clear };
};
