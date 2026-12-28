import { Spec } from '@generated/proto/common';
import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';
import { subscribeTooltips, tooltipsVersion } from '@sim/proto/tooltips';
import { NoticeIcon, type NoticeLevel } from '@ui-kit/Notice';
import { type ReactNode, useSyncExternalStore } from 'react';

import { ENCHANT_NOTICES, ENCHANT_RATE_NOTICES, ITEM_INFO_NOTICES, ITEM_NOTICES, ITEM_RATE_NOTICES } from '../../item_notices';

export interface ItemNoticeIconViewProps {
	level: NoticeLevel;
	/** The notices, shown in a clickable tooltip on the icon. */
	children: ReactNode;
}

export const ItemNoticeIconView = ({ level, children }: ItemNoticeIconViewProps) => (
	<div className="relative z-1 flex items-center">
		<NoticeIcon
			level={level}
			size="1x"
			label={i18n.t(level === 'info' ? 'common.list_picker.additional_information' : 'common.list_picker.warnings')}
			className="mr-2">
			{children}
		</NoticeIcon>
	</div>
);

export interface ItemNoticeIconProps {
	itemId?: number;
	enchantId?: number;
	additionalNotice?: ReactNode;
	additionalInfo?: ReactNode;
}

export const ItemNoticeIcon = ({ itemId, enchantId, additionalNotice, additionalInfo }: ItemNoticeIconProps) => {
	const spec = usePlayer().getSpec();
	// The rate notices leave out a rate the proc's text states, which they learn once the texts load.
	useSyncExternalStore(subscribeTooltips, tooltipsVersion);

	const itemNotice = itemId ? ITEM_NOTICES.get(itemId) : undefined;
	const ownNotice = itemNotice?.[spec] || itemNotice?.[Spec.SpecUnknown];
	const enchantNotice = enchantId ? ENCHANT_NOTICES.get(enchantId) : undefined;
	const ownEnchantNotice = enchantNotice?.[spec] || enchantNotice?.[Spec.SpecUnknown];
	const infoNotice = itemId ? ITEM_INFO_NOTICES.get(itemId) : undefined;

	const itemRateNotice = itemId ? ITEM_RATE_NOTICES.get(itemId) : undefined;
	const enchantRateNotice = enchantId ? ENCHANT_RATE_NOTICES.get(enchantId) : undefined;

	if (!ownNotice && !ownEnchantNotice && !additionalNotice && !infoNotice && !additionalInfo && !itemRateNotice && !enchantRateNotice) return null;

	const warns = !!ownNotice || !!ownEnchantNotice || !!additionalNotice;

	return (
		<ItemNoticeIconView level={warns ? 'warning' : 'info'}>
			{ownNotice}
			{ownEnchantNotice}
			{additionalNotice}
			{infoNotice}
			{additionalInfo}
			{itemRateNotice}
			{enchantRateNotice}
		</ItemNoticeIconView>
	);
};
