import { chmod, copyFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { defineConfig } from 'tsup';

// `trash` shells out to a binary that sits next to its own module file, so the
// bundle has to carry a copy into dist/ for `new URL('macos-trash', import.meta.url)`
// to keep resolving.
const macosTrashBinary = fileURLToPath(new URL('lib/macos-trash', import.meta.resolve('trash')));

export default defineConfig({
  entry: ['src/cli.ts'],
  format: 'esm',
  platform: 'node',
  target: 'node24',
  clean: true,
  // Bundle dependencies so dist/ runs without node_modules — the Homebrew
  // formula ships nothing else. ink only reaches for react-devtools-core
  // behind a DEV-guarded dynamic import, so it stays external.
  noExternal: [/^(?!react-devtools-core$)/],
  external: ['react-devtools-core'],
  // Bundled CommonJS dependencies still call `require`, which an ESM output
  // does not define on its own.
  banner: {
    js: [
      "import { createRequire as __createRequire } from 'node:module';",
      'const require = __createRequire(import.meta.url);',
    ].join('\n'),
  },
  onSuccess: async () => {
    await copyFile(macosTrashBinary, 'dist/macos-trash');
    await chmod('dist/macos-trash', 0o755);
  },
});
