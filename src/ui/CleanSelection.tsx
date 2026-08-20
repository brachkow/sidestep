import dayjs from 'dayjs';
import { Box, Text, useApp, useInput } from 'ink';
import { useState } from 'react';
import type { Instance } from '../instances.js';

export type CleanCandidate = { instance: Instance; dirty: boolean };

export type CleanSelectionProps = {
  candidates: CleanCandidate[];
  preselectDirty?: boolean;
  onConfirm: (selected: CleanCandidate[]) => void;
  onCancel: () => void;
};

const plural = (count: number): string => (count === 1 ? 'instance' : 'instances');

export const CleanSelection = ({ candidates, preselectDirty, onConfirm, onCancel }: CleanSelectionProps) => {
  const { exit } = useApp();
  const [index, setIndex] = useState(0);
  const [checked, setChecked] = useState(
    () =>
      new Set(
        candidates
          .filter((candidate) => preselectDirty || !candidate.dirty)
          .map((candidate) => candidate.instance.name),
      ),
  );

  const toggle = (name: string) =>
    setChecked((current) => {
      const next = new Set(current);
      if (!next.delete(name)) next.add(name);
      return next;
    });

  const toggleAll = () =>
    setChecked((current) =>
      current.size === candidates.length ? new Set() : new Set(candidates.map(({ instance }) => instance.name)),
    );

  useInput((input, key) => {
    if (key.upArrow) setIndex((value) => Math.max(0, value - 1));
    if (key.downArrow) setIndex((value) => Math.min(candidates.length - 1, value + 1));
    if (input === ' ') toggle(candidates[index]!.instance.name);
    if (input === 'a') toggleAll();
    if (key.return) {
      onConfirm(candidates.filter((candidate) => checked.has(candidate.instance.name)));
      exit();
    }
    if (key.escape || input === 'q') {
      onCancel();
      exit();
    }
  });

  return (
    <Box flexDirection="column">
      <Text>Select instances to move to Trash</Text>
      {candidates.map((candidate, candidateIndex) => (
        <Box key={candidate.instance.name} gap={1}>
          <Text color={candidateIndex === index ? 'cyan' : undefined}>
            {candidateIndex === index ? '❯' : ' '} [{checked.has(candidate.instance.name) ? 'x' : ' '}]{' '}
            {candidate.instance.name}
          </Text>
          <Text dimColor>{dayjs(candidate.instance.createdAt).format('YYYY-MM-DD HH:mm')}</Text>
          {candidate.dirty && <Text color="yellow">uncommitted changes</Text>}
        </Box>
      ))}
      <Box marginTop={1}>
        <Text dimColor>
          ↑/↓ move · space toggle · a all · enter remove {checked.size} {plural(checked.size)} · esc cancel
        </Text>
      </Box>
    </Box>
  );
};
