import { spellTooltipAnchor } from '@sim/proto/tooltips';
import { useMemo } from 'react';

export const useTalentTooltipAnchor = (spellId: number): Record<string, string> => useMemo(() => spellTooltipAnchor(spellId, { talent: true }), [spellId]);
