#!/usr/bin/env node
import { program } from 'commander';
import packageJson from '../package.json' with { type: 'json' };
import { cleanCommand } from './commands/clean.js';
import { createCommand } from './commands/create.js';
import { herdrInstallCommand, herdrPruneCommand, herdrUninstallCommand } from './commands/herdr.js';
import { listCommand } from './commands/list.js';
import { removeCommand } from './commands/remove.js';
import { shrinkCommand } from './commands/shrink.js';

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
  .argument('<name>', 'instance name as shown by list, e.g. myapp/fix-login')
  .option('-f, --force', 'remove even with uncommitted changes')
  .action(removeCommand);

program
  .command('list')
  .description('List instances')
  .option('-i, --interactive', 'interactive UI with open/remove actions')
  .action(listCommand);

program
  .command('shrink')
  .description('Move dependency and build directories in every instance to the Trash')
  .action(shrinkCommand);

program
  .command('clean')
  .description('Pick instances to remove from a checklist')
  .option('-f, --force', 'preselect instances with uncommitted changes')
  .option('-y, --yes', 'skip the checklist and remove every candidate')
  .action(cleanCommand);

const herdr = program.command('herdr').description('herdr integration');

herdr
  .command('install')
  .description('Link the herdr plugin that prunes an instance when its workspace closes')
  .action(herdrInstallCommand);

herdr.command('uninstall').description('Unlink the herdr plugin').action(herdrUninstallCommand);

herdr
  .command('prune')
  .description('Prune the instance of a closed workspace (run by the herdr plugin)')
  .action(herdrPruneCommand);

await program.parseAsync();
