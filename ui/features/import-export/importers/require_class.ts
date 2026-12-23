import type { Class } from '@generated/proto/common';
import i18n from '@i18n/config';
import { classNames } from '@sim/proto/names';
import type { IndividualSimHost } from '@sim/sim_host';

/** Refuses an import made for another class. Loading one would equip gear the page's class cannot wear, such as its relics. */
export const requireClass = (host: IndividualSimHost<any>, charClass: Class) => {
	if (charClass !== host.player.getClass()) {
		throw new Error(i18n.t('import.errors.wrong_class', { expected: classNames.get(host.player.getClass()), found: classNames.get(charClass) }));
	}
};
