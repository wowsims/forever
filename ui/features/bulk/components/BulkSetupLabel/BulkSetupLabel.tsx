import type { SettingsGroup } from '@features/settings/model/settings_groups';
import i18n from '@i18n/config';
import { Icon, type IconName } from '@ui-kit/Icon';

type BuildKind = 'gear' | 'talents' | 'rotation' | 'settings';

/** Only a bundle's own list names the three settings parts one by one. */
export type BulkSetupKind = BuildKind | SettingsGroup;

const ICONS: Record<BulkSetupKind, IconName> = {
	gear: 'shirt',
	talents: 'book',
	rotation: 'list-check',
	settings: 'gear',
	character: 'gear',
	consumables: 'gear',
	buffs: 'gear',
};

const BULK_SETUP_KINDS: readonly BulkSetupKind[] = ['gear', 'talents', 'rotation', 'settings', 'character', 'consumables', 'buffs'];

/**
 * A build's four parts by kind, each its name or "Current ..." for the running one, and the three settings parts when
 * given. Null or left out leaves the part out.
 */
export type BulkSetupLabels = Readonly<Record<BuildKind, string | null> & Partial<Record<SettingsGroup, string | null>>>;

export interface BulkSetupLabelProps {
	kind: BulkSetupKind;
	/** The setup's name, or "Current ..." for the running one. */
	label: string;
}

// The kind shows as an icon. Screen readers get it as hidden text in front of the name.
export const BulkSetupLabel = ({ kind, label }: BulkSetupLabelProps) => (
	<>
		<Icon name={ICONS[kind]} fixedWidth />
		<span className="sr-only">{i18n.t(`bulk_tab.results.${kind}`)}</span>
		{label}
	</>
);

// One line per part, for a named build's tooltip and under a Compare set's number.
export const BulkSetupLines = ({ labels }: { labels: BulkSetupLabels }) =>
	BULK_SETUP_KINDS.map(kind => {
		const label = labels[kind] ?? null;
		return (
			label !== null && (
				<span key={kind} className="flex items-center gap-1">
					<BulkSetupLabel kind={kind} label={label} />
				</span>
			)
		);
	});

/** The parts as one line of text, which describes a named build for screen readers. */
export const bulkSetupText = (labels: BulkSetupLabels): string =>
	BULK_SETUP_KINDS.flatMap(kind => {
		const label = labels[kind] ?? null;
		return label === null ? [] : [`${i18n.t(`bulk_tab.results.${kind}`)} ${label}`];
	}).join(', ');
