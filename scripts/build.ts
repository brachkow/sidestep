import { rm } from 'node:fs/promises';
import type { BunPlugin } from 'bun';

// ink imports react-devtools-core behind a DEV-only guard, but the bundler still has to resolve it,
// so the package is replaced with an empty module instead of being shipped or left external.
const stubDevtools: BunPlugin = {
  name: 'stub-react-devtools-core',
  setup(build) {
    build.onResolve({ filter: /^react-devtools-core$/ }, () => ({ path: 'react-devtools-core', namespace: 'stub' }));
    build.onLoad({ filter: /.*/, namespace: 'stub' }, () => ({ contents: 'export default {}', loader: 'js' }));
  },
};

await rm('dist', { recursive: true, force: true });
await Bun.build({
  entrypoints: ['src/cli.ts'],
  plugins: [stubDevtools],
  compile: { outfile: 'dist/sidestep' },
});
