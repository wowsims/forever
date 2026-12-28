import { type VersusCondition, versusEffectValues } from '@features/gear/model/versus_state';
import type { PlayerStats } from '@generated/proto/api';
import type { ConsumesSpec } from '@generated/proto/common';
import type { Consumable } from '@generated/proto/db';
import { ActionId } from '@sim/proto/action_id';
import type { Database } from '@sim/proto/database';
import type { Gear } from '@sim/proto/gear';

/** A bonus that depends on the encounter, listed once for each mob type, creature family, area or zone it names. */
export interface ConditionBonus extends VersusCondition {
	source: string;
}

const KINDS: ReadonlyArray<VersusCondition['kind']> = ['mobType', 'family', 'area'];

/** The chosen consumables that grant stats in some zones. */
export const zoneConsumables = (consumes: ConsumesSpec, db: Database): Array<Consumable> =>
	[consumes.flaskId, consumes.foodId, ...consumes.elixirIds, ...consumes.extraIds].flatMap(id => {
		const consumable = id ? db.getConsumable(id) : undefined;
		return consumable?.zoneStats.length ? [consumable] : [];
	});

/**
 * The stats sheet sums the area stats over the items, so their sources come from the gear. A consumable's zone stats
 * reach the sheet only inside its zones, so they come from the consumables.
 */
export const conditionBonuses = (
	{ mobTypeBonuses, versusEffects }: Pick<PlayerStats, 'mobTypeBonuses' | 'versusEffects'>,
	gear: Gear,
	consumables: ReadonlyArray<Consumable>,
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
	...consumables.flatMap(consumable =>
		consumable.zoneStats.flatMap(({ zoneIds }) =>
			zoneIds.map(zoneId => ({ kind: 'zone' as const, value: zoneId, source: ActionId.fromItemId(consumable.id).equalityKey() })),
		),
	),
];
