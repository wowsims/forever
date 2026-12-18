import { type ProcRate, ProcRateKind } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { getCreatureFamilyI18nKey, getMobTypeI18nKey } from '@i18n/entity_mapping';
import { formatList } from '@sim/utils/format';

import { conditionName } from './versus_state';

const t = (key: string, values: Record<string, unknown> = {}): string => i18n.t(key, { ns: 'tooltips', ...values });

/** A mob type or creature family as a tooltip names the creatures, plural as the game writes it: "Dwarves". */
export const targetsName = (kind: 'mobType' | 'family', value: number): string =>
	kind === 'mobType' ? t(`mob_types.${getMobTypeI18nKey(value)}`) : t(`creature_families.${getCreatureFamilyI18nKey(value)}`);

/** The rate against the factor's targets or in its areas, such as "6% against Orcs", the rate written by `format`. Nothing with no factor. */
export const procRateFactorText = (rate: ProcRate, format: (value: number) => string): string | undefined => {
	if (rate.factor <= 0) return undefined;
	const kind = rate.kind === ProcRateKind.ProcRateKindChance ? 'chance' : 'ppm';
	const targets = [...rate.factorMobTypes.map(value => targetsName('mobType', value)), ...rate.factorFamilies.map(value => targetsName('family', value))];
	const areas = rate.factorAreas.map(value => conditionName({ kind: 'area', value }));
	const values = { rate: format(rate.rate * rate.factor), targets: formatList(targets), areas: formatList(areas) };
	return t(`proc_rate.${kind}_${areas.length ? 'in' : 'against'}`, values);
};
