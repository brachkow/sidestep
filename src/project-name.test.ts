import { mkdtemp, mkdir, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { basename, join } from 'node:path';
import { execa } from 'execa';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { projectName } from './project-name.js';

let parent: string;
let root: string;

beforeEach(async () => {
  parent = await mkdtemp(join(tmpdir(), 'sidestep-project-name-'));
  root = join(parent, 'demo-folder');
  await mkdir(root);
});

afterEach(async () => {
  await rm(parent, { recursive: true, force: true });
});

describe('projectName', () => {
  it('uses the folder name when the project is not a git repo', async () => {
    expect(await projectName(root)).toBe('demo-folder');
  });

  it('uses the folder name when the repo has no origin remote', async () => {
    await execa('git', ['init'], { cwd: root });

    expect(await projectName(root)).toBe('demo-folder');
  });

  it('uses the repo name from an https origin remote', async () => {
    await execa('git', ['init'], { cwd: root });
    await execa('git', ['remote', 'add', 'origin', 'https://github.com/user/remote-repo.git'], { cwd: root });

    expect(await projectName(root)).toBe('remote-repo');
  });

  it('uses the repo name from an ssh origin remote', async () => {
    await execa('git', ['init'], { cwd: root });
    await execa('git', ['remote', 'add', 'origin', 'git@github.com:user/ssh-repo.git'], { cwd: root });

    expect(await projectName(root)).toBe('ssh-repo');
  });

  it('sanitizes names for directory use', async () => {
    const messy = join(parent, 'My Project.Name');
    await mkdir(messy);

    expect(await projectName(messy)).toBe('my-project-name');
  });

  it('sanitizes the parent temp folder name itself', async () => {
    expect(await projectName(parent)).toBe(basename(parent).toLowerCase());
  });
});
