import { readFile } from 'node:fs/promises';
import { join, sep } from 'node:path';
import createIgnore from 'ignore';
import { SIDESTEP_DIR } from './instances.js';

export const IGNORE_FILE = '.sidestepignore';

export const DEFAULT_IGNORE = [
  'node_modules/',
  `${SIDESTEP_DIR}/`,
  'dist/',
  'build/',
  'out/',
  'coverage/',
  'target/',
  '.next/',
  '.nuxt/',
  '.output/',
  '.svelte-kit/',
  '.astro/',
  '.parcel-cache/',
  '.turbo/',
  '.vite/',
  '.cache/',
  '.venv/',
  'venv/',
  '__pycache__/',
  '.pytest_cache/',
  '.mypy_cache/',
  '.ruff_cache/',
  '.gradle/',
  '.tox/',
  '.bundle/',
  'vendor/bundle/',
  'Pods/',
  '.dart_tool/',
  '_build/',
  '.elixir_ls/',
  '.stack-work/',
  '.terraform/',
  '.direnv/',
];

export type IgnoreMatcher = (relativePath: string, isDirectory: boolean) => boolean;

const toPosix = (relativePath: string): string => relativePath.split(sep).join('/');

export const createIgnoreMatcher = (patterns: string[]): IgnoreMatcher => {
  const matcher = createIgnore().add(patterns);
  return (relativePath, isDirectory) => matcher.ignores(`${toPosix(relativePath)}${isDirectory ? '/' : ''}`);
};

export const readIgnorePatterns = async (root: string): Promise<string[]> => {
  try {
    return (await readFile(join(root, IGNORE_FILE), 'utf8')).split('\n');
  } catch {
    return DEFAULT_IGNORE;
  }
};

export const loadIgnoreMatcher = async (root: string): Promise<IgnoreMatcher> =>
  createIgnoreMatcher(await readIgnorePatterns(root));
