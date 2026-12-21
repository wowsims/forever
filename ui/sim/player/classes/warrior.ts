import { Class } from '@generated/proto/common';

import type { WarriorSpecs } from '../../proto/spec_types';
import { wowheadIconUrl } from '../../proto/wowhead';
import { IconSize, PlayerClass } from '../player_class';
import { PlayerSpec } from '../player_spec';
import { DpsWarrior, ProtectionWarrior } from '../specs/warrior';
import { getClassArmorTypes, getClassRaces, getClassRangedWeaponTypes, getClassWeaponTypes } from './capabilities';

export class Warrior extends PlayerClass<Class.ClassWarrior> {
	static classID = Class.ClassWarrior as Class.ClassWarrior;
	static friendlyName = 'Warrior';
	static hexColor = '#c79c6e';
	static specs: Record<string, PlayerSpec<WarriorSpecs>> = {
		[DpsWarrior.friendlyName]: DpsWarrior,
		[ProtectionWarrior.friendlyName]: ProtectionWarrior,
	};
	static races = getClassRaces(Warrior.classID);
	static armorTypes = getClassArmorTypes(Warrior.classID);
	static weaponTypes = getClassWeaponTypes(Warrior.classID);
	static rangedWeaponTypes = getClassRangedWeaponTypes(Warrior.classID);

	readonly classID = Warrior.classID;
	readonly friendlyName = Warrior.friendlyName;
	readonly hexColor = Warrior.hexColor;
	readonly specs = Warrior.specs;
	readonly races = Warrior.races;
	readonly armorTypes = Warrior.armorTypes;
	readonly weaponTypes = Warrior.weaponTypes;
	readonly rangedWeaponTypes = Warrior.rangedWeaponTypes;

	static getIcon = (size: IconSize): string => {
		return wowheadIconUrl('classicon_warrior', size);
	};

	getIcon = (size: IconSize): string => {
		return Warrior.getIcon(size);
	};
}
