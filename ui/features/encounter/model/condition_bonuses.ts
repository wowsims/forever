import { type VersusChip, versusEffectValues } from '@features/gear/model/versus_state';
import type { PlayerStats } from '@generated/proto/api';
import { ActionId } from '@sim/proto/action_id';
import type { Gear } from '@sim/proto/gear';

/** A bonus that depends on the encounter, listed once for each mob type, creature family or area it names. */
export interface ConditionBonus extends Pick<VersusChip, 'kind' | 'value'> {
	source: string;
}

const KINDS: ReadonlyArray<VersusChip['kind']> = ['mobType', 'family', 'area'];

/** The stats sheet sums the area stats over the items, so their sources come from the gear. */
export const conditionBonuses = (
	{ mobTypeBonuses, versusEffects }: Pick<PlayerStats, 'mobTypeBonuses' | 'versusEffects'>,
	gear: Gear,
): Array<ConditionBonus> => [
	...mobTypeBonuses.flatMap(({ mobType, sources }) =>
		sources.map(({ actionId }) => ({ kind: 'mobType' as const, value: mobType, source: ActionId.fromProto(actionId!).equalityKey() })),
	),
	...versusEffects.flatMap(effect =>
		KINDS.flatMap(kind => versusEffectValues(effect, kind).map(value => ({ kind, value, source: ActionId.fromProto(effect.source!).equalityKey() }))),
	),
	...gear.asArray().flatMap(equipped =>
		(equipped?.item.scalingOptions[0]?.areaStats ?? []).map(({ areaType }) => ({
			kind: 'area' as const,
			value: areaType,
			source: ActionId.fromItemId(equipped!.id).equalityKey(),
		})),
	),
];
