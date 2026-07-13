import { describe, expect, it } from 'vitest';
import { generateName } from './names.js';

describe('generateName', () => {
  it('produces two hyphen-joined lowercase words', () => {
    const { name } = generateName(new Set());

    expect(name).toMatch(/^[a-z]+-[a-z]+$/);
  });

  it('never returns a name that already exists', () => {
    const existing = new Set<string>();

    for (let i = 0; i < 300; i += 1) {
      const { name } = generateName(existing);

      expect(existing.has(name)).toBe(false);
      existing.add(name);
    }
  });

  it('prepends the given prefix', () => {
    const { name } = generateName(new Set(), { prefix: 'my-repo' });

    expect(name).toMatch(/^my-repo-[a-z]+-[a-z]+$/);
  });

  it('keeps the short name free of the prefix', () => {
    const { name, shortName } = generateName(new Set(), { prefix: 'my-repo' });

    expect(shortName).toMatch(/^[a-z]+-[a-z]+$/);
    expect(name).toBe(`my-repo-${shortName}`);
  });

  it('equals the short name when there is no prefix', () => {
    const { name, shortName } = generateName(new Set());

    expect(name).toBe(shortName);
  });

  it('places the base between prefix and random words', () => {
    const { name } = generateName(new Set(), { prefix: 'my-repo', base: 'fix-login' });

    expect(name).toMatch(/^my-repo-fix-login-[a-z]+-[a-z]+$/);
  });

  it('starts the short name with the base', () => {
    const { name, shortName } = generateName(new Set(), { prefix: 'my-repo', base: 'fix-login' });

    expect(shortName).toMatch(/^fix-login-[a-z]+-[a-z]+$/);
    expect(name).toBe(`my-repo-${shortName}`);
  });

  it('uses a base without a prefix', () => {
    const { name, shortName } = generateName(new Set(), { base: 'fix-login' });

    expect(name).toBe(shortName);
    expect(name).toMatch(/^fix-login-[a-z]+-[a-z]+$/);
  });

  it('avoids collisions on the full prefixed name', () => {
    const existing = new Set<string>();

    for (let i = 0; i < 300; i += 1) {
      const { name } = generateName(existing, { prefix: 'my-repo' });

      expect(existing.has(name)).toBe(false);
      existing.add(name);
    }
  });
});
