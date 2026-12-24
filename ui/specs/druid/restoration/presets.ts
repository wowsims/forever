import * as PresetUtils from '@app/preset_utils';
import * as Consumables from '@features/settings/model/consumables_auto_gen';
import { ConsumesSpec, Profession, Spec, UnitReference } from '@generated/proto/common';
import { RestorationDruid_Options as RestorationDruidOptions } from '@generated/proto/druid';
import { SavedTalents } from '@generated/proto/ui';

import RestoTestingBuildJson from './builds/resto_testing.build.json';
import PreraidGear from './gear_sets/preraid.gear.json';

// Level 60 healing blues from dungeons, quests, reputations and crafting: the Healer Priest's pre-raid set
// with Mystic Mushroom for its wand. A placeholder until Phase 1 gear is known.
export const GEAR_PRERAID = PresetUtils.makePresetGear('Pre-raid', PreraidGear, {
	devOnly: true,
	tooltip: 'Level 60 healing blues from dungeons, quests, reputations and crafting. A placeholder until the Phase 1 gear is known.',
});

export const DefaultOptions = RestorationDruidOptions.create({
	classOptions: {
		innervateTarget: UnitReference.create(),
	},
});

export const DefaultConsumables = ConsumesSpec.create({
	foodId: Consumables.SoaringPamplona.id,
	resourcePotId: Consumables.MajorManaPotion.id,
});

export const OtherDefaults = {
	distanceFromTarget: 20,
	profession1: Profession.Tailoring,
	profession2: Profession.Enchanting,
};

export const ROTATION_RESTO_DEFAULT = PresetUtils.makePresetAPLRotation('Restoration Testing', RestoTestingBuildJson.player.rotation);

export const RestoTestingBuild = PresetUtils.makePresetBuildFromJSON('Restoration Testing', Spec.SpecRestorationDruid, RestoTestingBuildJson);

export const RestorationTalents = PresetUtils.makePresetTalents('Restoration', SavedTalents.create({ talentsString: '45302001--0553005103113051' }));
