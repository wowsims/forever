import i18n from '@i18n/config';

/** The two value kinds SIML writes as a word between their operands. */
export type Joiner = 'and' | 'or';

export const JOINERS: ReadonlyArray<Joiner> = ['and', 'or'];

/** The word SIML writes between the operands of a `joiner` list. */
export const joinerWord = (joiner: Joiner): string => i18n.t(`rotation_tab.apl.values.${joiner === 'and' ? 'all_of' : 'any_of'}.joiner`);
