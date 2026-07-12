import dayjs from 'dayjs';
import { Box, Text, useApp, useInput } from 'ink';
import { useState } from 'react';
import type { Instance } from '../instances.js';
import type { RemoveOptions, RemoveOutcome } from '../removal.js';

export type InstanceListProps = {
  instances: Instance[];
  remove: (instance: Instance, options: RemoveOptions) => Promise<RemoveOutcome>;
  onOpen: (path: string) => void;
};

type Mode = 'browse' | 'actions' | 'confirm-force';

const ACTIONS = ['open', 'remove'] as const;

export const InstanceList = ({ instances: initialInstances, remove, onOpen }: InstanceListProps) => {
  const { exit } = useApp();
  const [instances, setInstances] = useState(initialInstances);
  const [index, setIndex] = useState(0);
  const [actionIndex, setActionIndex] = useState(0);
  const [mode, setMode] = useState<Mode>('browse');
  const [message, setMessage] = useState('');

  const current = instances[index];

  const removeCurrent = async (force: boolean) => {
    if (!current) return;
    const outcome = await remove(current, { force });
    if (outcome === 'dirty') {
      setMode('confirm-force');
      return;
    }
    const next = instances.filter((instance) => instance.name !== current.name);
    setInstances(next);
    setIndex(Math.min(index, Math.max(0, next.length - 1)));
    setMessage(`Moved "${current.name}" to Trash.`);
    setMode('browse');
    if (next.length === 0) exit();
  };

  const runAction = {
    open: () => {
      if (!current) return;
      onOpen(current.path);
      exit();
    },
    remove: () => {
      void removeCurrent(false);
    },
  };

  const handleBrowse = (input: string, key: { upArrow: boolean; downArrow: boolean; return: boolean }) => {
    if (key.upArrow) setIndex((value) => Math.max(0, value - 1));
    if (key.downArrow) setIndex((value) => Math.min(instances.length - 1, value + 1));
    if (key.return) {
      setActionIndex(0);
      setMessage('');
      setMode('actions');
    }
  };

  const handleActions = (
    input: string,
    key: { escape: boolean; leftArrow: boolean; rightArrow: boolean; return: boolean },
  ) => {
    if (key.escape) {
      setMode('browse');
      return;
    }
    if (key.leftArrow) setActionIndex((value) => Math.max(0, value - 1));
    if (key.rightArrow) setActionIndex((value) => Math.min(ACTIONS.length - 1, value + 1));
    if (key.return) runAction[ACTIONS[actionIndex]!]();
  };

  const handleConfirmForce = (input: string, key: { escape: boolean }) => {
    if (input === 'y') {
      void removeCurrent(true);
      return;
    }
    if (input === 'n' || key.escape) setMode('browse');
  };

  useInput((input, key) => {
    if (input === 'q') {
      exit();
      return;
    }
    if (key.escape && mode === 'browse') {
      exit();
      return;
    }
    const handle = {
      browse: () => handleBrowse(input, key),
      actions: () => handleActions(input, key),
      'confirm-force': () => handleConfirmForce(input, key),
    };
    handle[mode]();
  });

  return (
    <Box flexDirection="column">
      {instances.map((instance, instanceIndex) => (
        <Box key={instance.name} gap={2}>
          <Text color={instanceIndex === index ? 'cyan' : undefined}>
            {instanceIndex === index ? '❯' : ' '} {instance.name}
          </Text>
          <Text dimColor>{dayjs(instance.createdAt).format('YYYY-MM-DD HH:mm')}</Text>
          <Text dimColor>{instance.path}</Text>
        </Box>
      ))}
      {mode === 'browse' && (
        <Box marginTop={1}>
          <Text dimColor>↑/↓ select · enter actions · q quit</Text>
        </Box>
      )}
      {mode === 'actions' && current && (
        <Box gap={2} marginTop={1}>
          {ACTIONS.map((action, currentActionIndex) => (
            <Text key={action} inverse={currentActionIndex === actionIndex}>
              {` ${action} `}
            </Text>
          ))}
          <Text dimColor>←/→ · enter run · esc back</Text>
        </Box>
      )}
      {mode === 'confirm-force' && current && (
        <Box marginTop={1}>
          <Text color="yellow">
            "{current.name}" has uncommitted changes — force remove? (y/n)
          </Text>
        </Box>
      )}
      {message !== '' && (
        <Box marginTop={1}>
          <Text color="green">{message}</Text>
        </Box>
      )}
    </Box>
  );
};
