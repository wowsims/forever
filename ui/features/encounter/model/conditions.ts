import type { VersusCondition } from '@features/gear/model/versus_state';
import { AreaType, CreatureFamily, MobType, Target as TargetProto } from '@generated/proto/common';
import { type Encounter, SEASONS, TIMES_OF_DAY } from '@sim/raid/encounter';

// The families each mob type holds. Aquatic spans beasts, elementals and humanoids, Serpentine beasts and humanoids,
// Troll and Elf humanoids and undead.
const creatureFamiliesByMobType: Partial<Record<MobType, ReadonlyArray<CreatureFamily>>> = {
	[MobType.MobTypeBeast]: [
		CreatureFamily.CreatureFamilyAquatic,
		CreatureFamily.CreatureFamilyDinosaur,
		CreatureFamily.CreatureFamilySerpentine,
		CreatureFamily.CreatureFamilySwine,
		CreatureFamily.CreatureFamilyWolf,
	],
	[MobType.MobTypeDemon]: [CreatureFamily.CreatureFamilySatyr],
	[MobType.MobTypeElemental]: [
		CreatureFamily.CreatureFamilyEarthElemental,
		CreatureFamily.CreatureFamilyFireElemental,
		CreatureFamily.CreatureFamilyPlant,
		CreatureFamily.CreatureFamilyAquatic,
	],
	[MobType.MobTypeGiant]: [CreatureFamily.CreatureFamilyMountainGiant],
	[MobType.MobTypeHumanoid]: [
		CreatureFamily.CreatureFamilyDwarf,
		CreatureFamily.CreatureFamilyElf,
		CreatureFamily.CreatureFamilyFurbolg,
		CreatureFamily.CreatureFamilyMurloc,
		CreatureFamily.CreatureFamilyNaga,
		CreatureFamily.CreatureFamilyOgre,
		CreatureFamily.CreatureFamilyOrc,
		CreatureFamily.CreatureFamilySerpentine,
		CreatureFamily.CreatureFamilyTroll,
		CreatureFamily.CreatureFamilyWorgen,
		CreatureFamily.CreatureFamilyAquatic,
	],
	[MobType.MobTypeUndead]: [CreatureFamily.CreatureFamilyElf, CreatureFamily.CreatureFamilyTroll],
};

export const creatureFamiliesOf = (mobType: MobType): ReadonlyArray<CreatureFamily> => creatureFamiliesByMobType[mobType] ?? [];

/** A family the new mob type does not hold is cleared. */
export const setMobType = (target: TargetProto, mobType: MobType) => {
	target.mobType = mobType;
	if (!creatureFamiliesOf(mobType).includes(target.creatureFamily)) {
		target.creatureFamily = CreatureFamily.CreatureFamilyUnknown;
	}
};

export const modifyTargets = (encounter: Encounter, modify: (target: TargetProto) => void) =>
	encounter.setTargets(
		encounter.getTargets().map(target => {
			const clone = TargetProto.clone(target);
			modify(clone);
			return clone;
		}),
	);

/** Puts the whole encounter in or out of the condition: every target for a mob type or family. Out of a zone is Custom. */
export const setCondition = (encounter: Encounter, { kind, value }: VersusCondition, active: boolean) => {
	if (kind === 'mobType') {
		modifyTargets(encounter, target => setMobType(target, active ? value : MobType.MobTypeUnknown));
	} else if (kind === 'zone') {
		encounter.setZone(active ? value : 0);
	} else if (kind === 'family') {
		modifyTargets(encounter, target => {
			// Without a mob type the target counts as the one its family implies.
			if (active && !creatureFamiliesOf(target.mobType).includes(value)) target.mobType = MobType.MobTypeUnknown;
			target.creatureFamily = active ? value : CreatureFamily.CreatureFamilyUnknown;
		});
	} else if (TIMES_OF_DAY.includes(value)) {
		encounter.setTimeOfDay(active ? value : AreaType.AreaTypeUnknown);
	} else if (SEASONS.includes(value)) {
		encounter.setSeason(active ? value : AreaType.AreaTypeUnknown);
	} else if (value === AreaType.AreaTypeWater) {
		encounter.setInWater(active);
	} else {
		const others = encounter.getAreaTypes().filter(areaType => areaType !== value);
		encounter.setAreaTypes(active ? [...others, value] : others);
	}
};
