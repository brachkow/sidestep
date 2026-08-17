import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { createIgnoreMatcher, DEFAULT_IGNORE, loadIgnoreMatcher, readIgnorePatterns } from './ignore.js';

let root: string;

beforeEach(async () => {
  root = await mkdtemp(join(tmpdir(), 'sidestep-ignore-'));
});

afterEach(async () => {
  await rm(root, { recursive: true, force: true });
});

describe('readIgnorePatterns', () => {
  it('falls back to the default list when the project has no .sidestepignore', async () => {
    expect(await readIgnorePatterns(root)).toEqual(DEFAULT_IGNORE);
  });

  it('reads the patterns from .sidestepignore when the project has one', async () => {
    await writeFile(join(root, '.sidestepignore'), 'tmp/\n*.log\n');

    expect(await readIgnorePatterns(root)).toContain('tmp/');
  });
});

describe('loadIgnoreMatcher', () => {
  it('replaces the defaults with the project patterns', async () => {
    await writeFile(join(root, '.sidestepignore'), 'tmp/\n');
    const ignores = await loadIgnoreMatcher(root);

    expect(ignores('tmp', true)).toBe(true);
    expect(ignores('dist', true)).toBe(false);
  });

  it('ignores the default outputs when the project has no .sidestepignore', async () => {
    const ignores = await loadIgnoreMatcher(root);

    expect(ignores('dist', true)).toBe(true);
    expect(ignores('node_modules', true)).toBe(true);
  });
});

describe('createIgnoreMatcher', () => {
  it('matches a directory pattern at any depth', () => {
    const ignores = createIgnoreMatcher(['dist/']);

    expect(ignores(join('packages', 'app', 'dist'), true)).toBe(true);
  });

  it('leaves a file that shares the name of a directory pattern alone', () => {
    const ignores = createIgnoreMatcher(['dist/']);

    expect(ignores('dist', false)).toBe(false);
  });

  it('matches file patterns', () => {
    const ignores = createIgnoreMatcher(['*.log']);

    expect(ignores(join('logs', 'debug.log'), false)).toBe(true);
  });

  it('anchors patterns that start with a slash to the project root', () => {
    const ignores = createIgnoreMatcher(['/build/']);

    expect(ignores('build', true)).toBe(true);
    expect(ignores(join('packages', 'app', 'build'), true)).toBe(false);
  });

  it('honours negated patterns', () => {
    const ignores = createIgnoreMatcher(['dist/', '!packages/app/dist/']);

    expect(ignores(join('packages', 'app', 'dist'), true)).toBe(false);
  });

  it('skips comments and blank lines', () => {
    const ignores = createIgnoreMatcher(['# build outputs', '', 'dist/']);

    expect(ignores('dist', true)).toBe(true);
    expect(ignores('src', true)).toBe(false);
  });
});
