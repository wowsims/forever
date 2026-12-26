import type { VersusCondition } from '@features/gear/model/versus_state';
import { AreaType, CreatureFamily, MobType, Target as TargetProto } from '@generated/proto/common';
import { translateCreatureFamily, translateMobType } from '@i18n/localization';
import { type Encounter, SEASONS, TIMES_OF_DAY } from '@sim/raid/encounter';
import { distinct } from '@sim/utils/collections';

// The families each mob type holds. A family under more than one mob type has creatures of each: undead trolls and
// elves, druids in animal form (beast elves), ancients and dryads (giant and humanoid plants), stone giants (giant
// earth elementals), quilboars (humanoid swine), Gharalis the Abyssal (an undead dinosaur) and winged beasts and
// demons (EV-0323).
const creatureFamiliesByMobType: Partial<Record<MobType, ReadonlyArray<CreatureFamily>>> = {
	[MobType.MobTypeBeast]: [
		CreatureFamily.CreatureFamilyAquatic,
		CreatureFamily.CreatureFamilyDinosaur,
		CreatureFamily.CreatureFamilyElf,
		CreatureFamily.CreatureFamilySerpentine,
		CreatureFamily.CreatureFamilySwine,
		CreatureFamily.CreatureFamilyWinged,
		CreatureFamily.CreatureFamilyWolf,
	],
	[MobType.MobTypeDemon]: [CreatureFamily.CreatureFamilySatyr, CreatureFamily.CreatureFamilyWinged],
	[MobType.MobTypeElemental]: [
		CreatureFamily.CreatureFamilyEarthElemental,
		CreatureFamily.CreatureFamilyFireElemental,
		CreatureFamily.CreatureFamilyPlant,
		CreatureFamily.CreatureFamilyAquatic,
	],
	[MobType.MobTypeGiant]: [CreatureFamily.CreatureFamilyEarthElemental, CreatureFamily.CreatureFamilyMountainGiant, CreatureFamily.CreatureFamilyPlant],
	[MobType.MobTypeHumanoid]: [
		CreatureFamily.CreatureFamilyDwarf,
		CreatureFamily.CreatureFamilyElf,
		CreatureFamily.CreatureFamilyFurbolg,
		CreatureFamily.CreatureFamilyMurloc,
		CreatureFamily.CreatureFamilyNaga,
		CreatureFamily.CreatureFamilyOgre,
		CreatureFamily.CreatureFamilyOrc,
		CreatureFamily.CreatureFamilyPlant,
		CreatureFamily.CreatureFamilySerpentine,
		CreatureFamily.CreatureFamilySwine,
		CreatureFamily.CreatureFamilyTroll,
		CreatureFamily.CreatureFamilyWorgen,
		CreatureFamily.CreatureFamilyAquatic,
	],
	[MobType.MobTypeUndead]: [CreatureFamily.CreatureFamilyDinosaur, CreatureFamily.CreatureFamilyElf, CreatureFamily.CreatureFamilyTroll],
};

export const creatureFamiliesOf = (mobType: MobType): ReadonlyArray<CreatureFamily> => creatureFamiliesByMobType[mobType] ?? [];

export const mobTypeEnumValues = [
	MobType.MobTypeUnknown,
	MobType.MobTypeBeast,
	MobType.MobTypeDemon,
	MobType.MobTypeDragonkin,
	MobType.MobTypeElemental,
	MobType.MobTypeGiant,
	MobType.MobTypeHumanoid,
	MobType.MobTypeMechanical,
	MobType.MobTypeUndead,
].map(value => ({ name: translateMobType(value), value }));

/** The families the mob type holds, and the target's own when the type does not hold it. */
export const creatureFamilyValues = (mobType: MobType, family: CreatureFamily) =>
	distinct([CreatureFamily.CreatureFamilyUnknown, ...creatureFamiliesOf(mobType), family]).map(value => ({ name: translateCreatureFamily(value), value }));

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
