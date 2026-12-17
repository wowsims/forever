import { Class } from '@generated/proto/common';

import type { DruidSpecs } from '../../proto/spec_types';
import { wowheadIconUrl } from '../../proto/wowhead';
import { IconSize, PlayerClass } from '../player_class';
import { PlayerSpec } from '../player_spec';
import { BalanceDruid, FeralBearDruid, FeralCatDruid, RestorationDruid } from '../specs/druid';
import { getClassArmorTypes, getClassRaces, getClassRangedWeaponTypes, getClassWeaponTypes } from './capabilities';

export class Druid extends PlayerClass<Class.ClassDruid> {
	static classID = Class.ClassDruid as Class.ClassDruid;
	static friendlyName = 'Druid';
	static hexColor = '#ff7d0a';
	static specs: Record<string, PlayerSpec<DruidSpecs>> = {
		[BalanceDruid.friendlyName]: BalanceDruid,
		[FeralCatDruid.friendlyName]: FeralCatDruid,
		[FeralBearDruid.friendlyName]: FeralBearDruid,
		[RestorationDruid.friendlyName]: RestorationDruid,
	};

	static races = getClassRaces(Druid.classID);
	static armorTypes = getClassArmorTypes(Druid.classID);
	static weaponTypes = getClassWeaponTypes(Druid.classID);
	static rangedWeaponTypes = getClassRangedWeaponTypes(Druid.classID);

	readonly classID = Druid.classID;
	readonly friendlyName = Druid.friendlyName;
	readonly hexColor = Druid.hexColor;
	readonly specs = Druid.specs;
	readonly races = Druid.races;
	readonly armorTypes = Druid.armorTypes;
	readonly weaponTypes = Druid.weaponTypes;
	readonly rangedWeaponTypes = Druid.rangedWeaponTypes;

	static getIcon = (size: IconSize): string => {
		return wowheadIconUrl('classicon_druid', size);
	};

	getIcon = (size: IconSize): string => {
		return Druid.getIcon(size);
	};
}
