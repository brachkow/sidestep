import { describe, expect, it } from 'vitest';
import { formatDuration } from './duration.js';

describe('formatDuration', () => {
  it('formats sub-second durations as milliseconds', () => {
    expect(formatDuration(0)).toBe('0ms');
    expect(formatDuration(499.6)).toBe('500ms');
  });

  it('formats durations under a minute as seconds with one decimal', () => {
    expect(formatDuration(1000)).toBe('1.0s');
    expect(formatDuration(1540)).toBe('1.5s');
    expect(formatDuration(59_940)).toBe('59.9s');
  });

  it('formats durations over a minute as minutes and seconds', () => {
    expect(formatDuration(60_000)).toBe('1m 0s');
    expect(formatDuration(65_000)).toBe('1m 5s');
  });

  it('never rounds seconds up to 60', () => {
    expect(formatDuration(119_600)).toBe('2m 0s');
  });
});
