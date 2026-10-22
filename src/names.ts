const ADJECTIVES = [
  'brave',
  'calm',
  'clever',
  'crisp',
  'daring',
  'eager',
  'fancy',
  'fleet',
  'gentle',
  'glad',
  'grand',
  'happy',
  'hardy',
  'humble',
  'jolly',
  'keen',
  'kind',
  'lively',
  'loyal',
  'lucky',
  'merry',
  'mild',
  'neat',
  'nimble',
  'noble',
  'plucky',
  'proud',
  'quick',
  'quiet',
  'rapid',
  'ready',
  'sharp',
  'shiny',
  'sleek',
  'smart',
  'snappy',
  'solid',
  'spry',
  'stout',
  'sunny',
  'swift',
  'tidy',
  'tough',
  'vivid',
  'warm',
  'wise',
  'witty',
  'zesty',
] as const;

const NOUNS = [
  'badger',
  'beaver',
  'bison',
  'crane',
  'deer',
  'dolphin',
  'falcon',
  'ferret',
  'finch',
  'fox',
  'gecko',
  'hare',
  'hawk',
  'heron',
  'ibex',
  'jay',
  'koala',
  'lemur',
  'lynx',
  'marmot',
  'marten',
  'mole',
  'moose',
  'newt',
  'otter',
  'owl',
  'panda',
  'pelican',
  'pika',
  'pony',
  'puffin',
  'quail',
  'rabbit',
  'raven',
  'robin',
  'salmon',
  'seal',
  'shrew',
  'sparrow',
  'stoat',
  'swan',
  'tapir',
  'tern',
  'toad',
  'trout',
  'vole',
  'wren',
  'yak',
] as const;

const randomItem = <T>(items: readonly T[]): T => items[Math.floor(Math.random() * items.length)]!;

const joinParts = (...parts: string[]): string => parts.filter((part) => part !== '').join('-');

// The prefix is the project dir the instance lives in, so the full name is a path under the sidestep home
const withPrefix = (prefix: string, shortName: string): string => (prefix === '' ? shortName : `${prefix}/${shortName}`);

export type GeneratedName = { name: string; shortName: string };

export type GenerateNameOptions = {
  prefix?: string;
  base?: string;
};

export const generateName = (existing: ReadonlySet<string>, options: GenerateNameOptions = {}): GeneratedName => {
  const { prefix = '', base = '' } = options;
  // A base already tells instances apart, so random words are only needed to break a tie
  if (base !== '') {
    const name = withPrefix(prefix, base);
    if (!existing.has(name)) return { name, shortName: base };
  }
  for (let attempt = 0; attempt < 100; attempt += 1) {
    const shortName = joinParts(base, `${randomItem(ADJECTIVES)}-${randomItem(NOUNS)}`);
    const name = withPrefix(prefix, shortName);
    if (!existing.has(name)) return { name, shortName };
  }
  for (let suffix = 2; ; suffix += 1) {
    const shortName = joinParts(base, `${randomItem(ADJECTIVES)}-${randomItem(NOUNS)}-${suffix}`);
    const name = withPrefix(prefix, shortName);
    if (!existing.has(name)) return { name, shortName };
  }
};
