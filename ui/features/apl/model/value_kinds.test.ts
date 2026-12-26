import { APLRotation } from '@generated/proto/apl';
import { makePlayer } from '@testing/apl/player';
import { describe, expect, it, vi } from 'vitest';

import { valueKindOptions } from './kind_options';
import { valueKinds } from './value_kinds';

vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));

// The fourth column is whether the value is offered before the fight too, and one that reads the clock is not. The last is its menu.
const PLAN_VALUES = [
	['targetIsActive', 'target_is_active', ['targetUnit'], true, 'target'],
	['numActiveAdds', 'num_active_adds', [], true, 'encounter'],
	['timeUntilTargetActive', 'time_until_target_active', ['targetUnit'], false, 'target'],
	['timeUntilTargetDies', 'time_until_target_dies', ['targetUnit'], false, 'target'],
	['timeUntilNextMove', 'time_until_next_move', [], false, 'unit'],
	['nextMoveDuration', 'next_move_duration', [], true, 'unit'],
	['ampIsActive', 'amp_is_active', ['ampType'], true, 'encounter'],
	['timeUntilAmp', 'time_until_amp', ['ampType'], false, 'encounter'],
	['bossAbilityIsActive', 'boss_ability_is_active', ['targetUnit', 'abilityName'], true, 'boss'],
	['timeUntilBossAbility', 'time_until_boss_ability', ['targetUnit', 'abilityName'], false, 'boss'],
	['bossAbilityCastTimeRemaining', 'boss_ability_cast_time_remaining', ['targetUnit', 'abilityName'], false, 'boss'],
	['bossAbilityIsKnown', 'boss_ability_is_known', ['targetUnit', 'abilityName'], true, 'boss'],
] as const;

describe('encounter plan values', () => {
	it.each(PLAN_VALUES)('offers %s in its menu during the fight, and before it only when it reads no clock', (kind, key, fields, prepull, menu) => {
		const player = makePlayer(APLRotation.create()) as any;
		const option = (isPrepull: boolean) => valueKindOptions(player, isPrepull, false).find(entry => entry.value === kind);
		expect(option(false)).toMatchObject({ label: `rotation_tab.apl.values.${key}.label`, submenu: [menu] });
		expect(option(true)).toEqual(prepull ? expect.objectContaining({ label: `rotation_tab.apl.values.${key}.label`, submenu: [menu] }) : undefined);
		expect(valueKinds[kind].fields.map(field => ('field' in field ? field.field : field.type))).toEqual(fields);
		if ((fields as readonly string[]).includes('abilityName')) {
			expect(valueKinds[kind].fields[0]).toEqual({ type: 'unit', field: 'targetUnit', unitSet: 'any_target' });
		}
	});
});
