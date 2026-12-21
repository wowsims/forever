import { Tabs } from '@base-ui/react/tabs';
import { BULK_TAB_ID, useActivateTab } from '@features/hooks/useActivateTab';
import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';
import type { BulkMode } from '@sim/state/sim_store';
import { TabNav, type TabNavProps } from '@ui-kit/TabNav';
import { useEffect } from 'react';

import { trackPageView } from '../../../../tracking/utils';
import { useBulkMode } from '../../hooks/useBulkMode';
import { bulkMenuModes, setBulkMode } from '../../model/mode';

const tabId = (mode: BulkMode) => `bulk-mode-${mode}`;
const settingsTabId = (id: string) => `bulk-${id}`;

export interface BulkModeTabsViewProps {
	modes: readonly BulkMode[];
	current: BulkMode;
	onPick: (mode: BulkMode) => void;
	/** The single sim's settings tabs, shown after the modes. Each opens its pane in place of the batch pane. */
	settings: ReadonlyArray<{ id: string; label: string }>;
	/** The settings tab whose pane is open, or null while the batch pane is. */
	openSettingsId: string | null;
	onOpenSettings: (id: string) => void;
	placement?: TabNavProps['placement'];
	className?: string;
}

// The Upgrades side's tab strip: one tab per batch mode, then the settings tabs, in the place the single sim's tabs take.
// It has its own `Tabs.Root` with no panels: every mode shares the one batch pane, and a settings tab opens the single
// sim's pane.
export const BulkModeTabsView = ({ modes, current, onPick, settings, openSettingsId, onOpenSettings, placement = 'top', className }: BulkModeTabsViewProps) => {
	const settingsTab = (value: string) => settings.find(tab => settingsTabId(tab.id) === value);
	return (
		<Tabs.Root
			className="contents"
			value={openSettingsId ? settingsTabId(openSettingsId) : tabId(current)}
			onValueChange={next => {
				const opened = settingsTab(String(next));
				if (opened) onOpenSettings(opened.id);
				else onPick(modes.find(mode => tabId(mode) === next) ?? current);
			}}>
			<TabNav
				variant="sim"
				placement={placement}
				className={className}
				testId="bulk-mode-tabs"
				tabs={[
					...modes.map(mode => ({
						id: tabId(mode),
						label: i18n.t(`bulk_tab.modes.${mode}.label`),
						badge: mode === 'drops' ? i18n.t('common.status.beta') : undefined,
					})),
					...settings.map(tab => ({ id: settingsTabId(tab.id), label: tab.label })),
				]}
			/>
		</Tabs.Root>
	);
};

export const BulkModeTabs = ({
	settings,
	openSettingsId,
	onOpenSettings,
	placement,
	className,
}: Pick<BulkModeTabsViewProps, 'settings' | 'openSettingsId' | 'onOpenSettings' | 'placement' | 'className'>) => {
	const player = usePlayer();
	const activate = useActivateTab();
	const { powerTools, runMode } = useBulkMode();
	// The strip mounts with the Upgrades side, so opening it reports the mode as well as a pick does.
	useEffect(() => trackPageView(i18n.t(`bulk_tab.modes.${runMode}.label`), `bulk-tab/${runMode}`), [runMode]);
	return (
		<BulkModeTabsView
			modes={bulkMenuModes(powerTools)}
			current={runMode}
			onPick={mode => {
				setBulkMode(player, mode);
				if (openSettingsId) activate(BULK_TAB_ID);
			}}
			settings={settings}
			openSettingsId={openSettingsId}
			onOpenSettings={onOpenSettings}
			placement={placement}
			className={className}
		/>
	);
};
