import { MobType } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateCreatureFamily, translateMobType } from '@i18n/localization';
import type { VersusLog } from '@sim/proto/combat_log';

/**
 * The target kind a hit took a versus bonus against: "Humanoid", "Humanoid (Orc)" with a creature family, "Humanoid,
 * mounted" with a mount, or "Mounted" where the target has no mob type.
 */
export const versusTargetName = (versus: VersusLog): string => {
	if (versus.mounted && versus.mobType === MobType.MobTypeUnknown && versus.creatureFamily === undefined) {
		return i18n.t('results_tab.details.timeline.versus.tag_mounted_only');
	}
	const target =
		versus.creatureFamily === undefined
			? translateMobType(versus.mobType)
			: i18n.t('results_tab.details.timeline.versus.tag_family', {
					target: translateMobType(versus.mobType),
					family: translateCreatureFamily(versus.creatureFamily),
				});
	return versus.mounted ? i18n.t('results_tab.details.timeline.versus.tag_mounted', { target }) : target;
};
