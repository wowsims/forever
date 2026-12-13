import { AreaType, Encounter as EncounterProto, HealingModel, MobType, Stat, Target as TargetProto } from '@generated/proto/common';

import { CURRENT_API_VERSION } from '../constants/other';
import { Stats } from '../proto/stats';

// The database's "Onyxia's Lair/Onyxia" preset (sim/encounters/onyxia_ai.go) for the tank specs' preset lists, which
// are built before the database loads. Her first ground phase lasts 145 s, ±23 s, and ends at 65% health, so no
// execute phase is reached (EV-0294).
export const onyxiaEncounterProto = (): EncounterProto =>
	EncounterProto.create({
		duration: 145,
		durationVariation: 23,
		executeProportion20: 0,
		executeProportion35: 0,
		zoneId: 2159,
		areaTypes: [AreaType.AreaTypeCavernous, AreaType.AreaTypeVolcanic],
		targets: [
			TargetProto.create({
				id: 10184,
				name: 'Onyxia',
				level: 63,
				mobType: MobType.MobTypeDragonkin,
				stats: Stats.fromMap({
					[Stat.StatArmor]: 3731,
					[Stat.StatAttackPower]: 450,
					[Stat.StatHealth]: 6044247,
				}).asProtoArray(),
				minBaseDamage: 6190,
				damageSpread: 0.115,
				swingSpeed: 2.5,
				parryHaste: true,
				canCrush: true,
			}),
		],
		apiVersion: CURRENT_API_VERSION,
	});

export const ONYXIA_HEALING_MODEL = HealingModel.create({
	hps: 1337,
	cadenceSeconds: 0.39,
	cadenceVariation: 0.93,
	absorbFrac: 0.036,
	burstWindow: 6,
	inspirationUptime: 0.42,
});
