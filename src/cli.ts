#!/usr/bin/env node
import { program } from 'commander';
import packageJson from '../package.json' with { type: 'json' };
import { cleanCommand } from './commands/clean.js';
import { createCommand } from './commands/create.js';
import { listCommand } from './commands/list.js';
import { removeCommand } from './commands/remove.js';

program
  .name('sidestep')
  .description('Full-copy project instances for running agents — no git worktrees')
  .version(packageJson.version);

program
  .command('create', { isDefault: true })
  .description('Copy the project into .sidestep/<random-name> and run setup (default command)')
  .argument('[branch]', 'branch to create and check out inside the copy')
  .option('-w, --worktree', 'use a git worktree instead of a full copy')
  .action(createCommand);

program
  .command('remove')
  .description('Move an instance to the Trash')
  .argument('<name>', 'instance name')
  .option('-f, --force', 'remove even with uncommitted changes')
  .action(removeCommand);

program
  .command('list')
  .description('List instances')
  .option('-i, --interactive', 'interactive UI with open/remove actions')
  .action(listCommand);

program
  .command('clean')
  .description('Show what would be removed, then remove all instances after confirmation')
  .option('-f, --force', 'remove even with uncommitted changes')
  .option('-y, --yes', 'skip the confirmation prompt')
  .action(cleanCommand);

await program.parseAsync();
