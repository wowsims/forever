import { Class } from '@generated/proto/common';

import type { RogueSpecs } from '../../proto/spec_types';
import { wowheadIconUrl } from '../../proto/wowhead';
import { IconSize, PlayerClass } from '../player_class';
import { PlayerSpec } from '../player_spec';
import { Rogue as RogueSpec } from '../specs/rogue';
import { getClassArmorTypes, getClassRaces, getClassRangedWeaponTypes, getClassWeaponTypes } from './capabilities';

export class Rogue extends PlayerClass<Class.ClassRogue> {
	static classID = Class.ClassRogue as Class.ClassRogue;
	static friendlyName = 'Rogue';
	static hexColor = '#fff569';
	static specs: Record<string, PlayerSpec<RogueSpecs>> = {
		[Rogue.friendlyName]: RogueSpec,
	};
	static races = getClassRaces(Rogue.classID);
	static armorTypes = getClassArmorTypes(Rogue.classID);
	static weaponTypes = getClassWeaponTypes(Rogue.classID);
	static rangedWeaponTypes = getClassRangedWeaponTypes(Rogue.classID);

	readonly classID = Rogue.classID;
	readonly friendlyName = Rogue.friendlyName;
	readonly hexColor = Rogue.hexColor;
	readonly specs = Rogue.specs;
	readonly races = Rogue.races;
	readonly armorTypes = Rogue.armorTypes;
	readonly weaponTypes = Rogue.weaponTypes;
	readonly rangedWeaponTypes = Rogue.rangedWeaponTypes;

	static getIcon = (size: IconSize): string => {
		return wowheadIconUrl('classicon_rogue', size);
	};

	getIcon = (size: IconSize): string => {
		return Rogue.getIcon(size);
	};
}
