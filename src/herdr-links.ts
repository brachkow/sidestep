import { readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { listInstances, sidestepHome } from './instances.js';

export const LINKS_FILE = '.herdr-workspaces.json';

type Links = Record<string, string>;

const linksPath = (): string => join(sidestepHome(), LINKS_FILE);

const readLinks = async (): Promise<Links> => {
  try {
    const parsed: unknown = JSON.parse(await readFile(linksPath(), 'utf8'));
    if (typeof parsed !== 'object' || parsed === null) return {};
    return Object.fromEntries(Object.entries(parsed).filter(([, name]) => typeof name === 'string')) as Links;
  } catch {
    return {};
  }
};

const writeLinks = async (links: Links): Promise<void> => {
  await writeFile(linksPath(), `${JSON.stringify(links, null, 2)}\n`);
};

export const linkedInstanceName = async (workspaceId: string): Promise<string | undefined> =>
  (await readLinks())[workspaceId];

// Entries whose instance is gone are dropped on every write, so the file cannot outgrow the home directory.
export const linkWorkspace = async (workspaceId: string, instanceName: string): Promise<void> => {
  const links = { ...(await readLinks()), [workspaceId]: instanceName };
  const names = new Set((await listInstances()).map((instance) => instance.name));
  await writeLinks(Object.fromEntries(Object.entries(links).filter(([, name]) => names.has(name))));
};

export const unlinkWorkspace = async (workspaceId: string): Promise<void> => {
  const links = await readLinks();
  if (!(workspaceId in links)) return;
  delete links[workspaceId];
  await writeLinks(links);
};
