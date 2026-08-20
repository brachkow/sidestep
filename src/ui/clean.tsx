import { render } from 'ink';
import { type CleanCandidate, CleanSelection } from './CleanSelection.js';

export const selectInstancesToClean = async (
  candidates: CleanCandidate[],
  preselectDirty: boolean,
): Promise<CleanCandidate[] | null> => {
  let selected: CleanCandidate[] | null = null;
  const { waitUntilExit } = render(
    <CleanSelection
      candidates={candidates}
      preselectDirty={preselectDirty}
      onConfirm={(confirmed) => {
        selected = confirmed;
      }}
      onCancel={() => {
        selected = null;
      }}
    />,
  );
  await waitUntilExit();
  return selected;
};
