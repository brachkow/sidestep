import prettyBytes from 'pretty-bytes';
import { listInstances } from '../instances.js';
import { shrinkInstances } from '../shrink.js';

const count = (value: number, singular: string, plural: string): string =>
  `${value} ${value === 1 ? singular : plural}`;

export const shrinkCommand = async (): Promise<void> => {
  const instances = await listInstances();
  if (instances.length === 0) {
    console.error('No instances to shrink.');
    return;
  }
  const { targets, bytes } = await shrinkInstances(instances);
  if (targets.length === 0) {
    console.error('Nothing to shrink.');
    return;
  }
  const instanceCount = new Set(targets.map((target) => target.instance.name)).size;
  const directories = count(targets.length, 'directory', 'directories');
  console.error(`Freed ${prettyBytes(bytes)} from ${directories} across ${count(instanceCount, 'instance', 'instances')}.`);
};
