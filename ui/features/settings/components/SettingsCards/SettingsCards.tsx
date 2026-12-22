import { Tabs } from '@base-ui/react/tabs';
import type { SettingsCardId, SettingsCardView } from '@features/settings/model/card_summaries';
import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import type { ResolvedIcon } from '@ui-kit/Field/types';
import { Icon } from '@ui-kit/Icon';
import { resolvedIconStyle } from '@ui-kit/utils/icons';
import { useRef } from 'react';

import { useFittingCount } from './hooks/useFittingCount';

export interface SettingsCardsProps {
	cards: SettingsCardView[];
	/** The card whose group shows. */
	open: SettingsCardId | null;
	/** Called for a pressed card while `stacked`. As tabs the cards report through the `onValueChange` of the caller's `Tabs.Root`. */
	onOpen: (id: SettingsCardId) => void;
	/** One column of plain buttons, for a phone. Otherwise a tab list, which needs a `Tabs.Root` whose value is the open card. */
	stacked: boolean;
}

/** One row of icons. Those that do not fit are counted in the last place. */
const CardIcons = ({ icons }: { icons: ReadonlyArray<ResolvedIcon> }) => {
	const row = useRef<HTMLSpanElement>(null);
	const fitting = useFittingCount(row);
	const shown = icons.length > fitting ? Math.max(fitting - 1, 1) : icons.length;
	return (
		<span ref={row} className="ui-settings-card-icons">
			{icons.slice(0, shown).map((icon, index) => (
				<span key={index} className="ui-settings-card-icon" style={resolvedIconStyle(icon)} />
			))}
			{shown < icons.length && <span className="ui-settings-card-more">{i18n.t('settings_tab.cards.more', { count: icons.length - shown })}</span>}
		</span>
	);
};

const CardContent = ({ card, open }: { card: SettingsCardView; open: boolean }) => (
	<>
		<span className="ui-settings-card-header">
			<span className="ui-settings-card-title">{card.title}</span>
			{card.tag && <span className="ui-settings-card-tag">{card.tag}</span>}
			{!open && <Icon name="chevron-right" className="ui-settings-card-chevron" />}
		</span>
		{card.lines.map((line, index) => (
			<span key={index} className="ui-settings-card-line">
				{line}
			</span>
		))}
		{card.icons.length > 0 && <CardIcons icons={card.icons} />}
	</>
);

/** A summary card per settings group, which opens the group. */
export const SettingsCards = ({ cards, open, onOpen, stacked }: SettingsCardsProps) => {
	const label = i18n.t('settings_tab.cards.label');
	const cardProps = ({ id, empty }: SettingsCardView) => ({
		className: 'ui-settings-card',
		'data-card': id,
		'data-testid': 'settings-card',
		'data-active': open === id ? '' : undefined,
		'data-empty': empty ? '' : undefined,
	});

	if (stacked) {
		return (
			<div className="ui-settings-cards" role="group" aria-label={label} data-stacked="">
				{cards.map(card => (
					<Button key={card.id} variant="unstyled" {...cardProps(card)} onClick={() => onOpen(card.id)}>
						<CardContent card={card} open={open === card.id} />
					</Button>
				))}
			</div>
		);
	}

	return (
		<Tabs.List className="ui-settings-cards" aria-label={label} activateOnFocus>
			{cards.map(card => (
				<Tabs.Tab key={card.id} value={card.id} {...cardProps(card)}>
					<CardContent card={card} open={open === card.id} />
				</Tabs.Tab>
			))}
		</Tabs.List>
	);
};
