import type { Class } from '@generated/proto/common';
import i18n from '@i18n/config';
import { classNames } from '@sim/proto/names';
import type { IndividualSimHost } from '@sim/sim_host';

/** Refuses an import made for another class: its gear would load whole, relics the page's class cannot wear among it. */
export const requireClass = (host: IndividualSimHost<any>, charClass: Class) => {
	if (charClass !== host.player.getClass()) {
		throw new Error(i18n.t('import.errors.wrong_class', { expected: host.player.getPlayerClass().friendlyName, found: classNames.get(charClass) }));
	}
};
