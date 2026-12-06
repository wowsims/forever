import { Tabs } from '@base-ui/react/tabs';
import { BULK_TAB_ID, useActivateTab } from '@features/hooks/useActivateTab';
import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';
import type { BulkMode } from '@sim/state/sim_store';
import { TabNav, type TabNavProps } from '@ui-kit/TabNav';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { cloneElement, type ReactElement, useId } from 'react';

import { useBulkMode } from '../../hooks/useBulkMode';
import { bulkMenuModes, setBulkMode } from '../../model/mode';

const tabId = (mode: BulkMode) => `bulk-mode-${mode}`;
const SETTINGS_ID = 'bulk-mode-settings';

export interface BulkModeTabsViewProps {
	modes: readonly BulkMode[];
	current: BulkMode;
	onPick: (mode: BulkMode) => void;
	/** The single sim's Settings pane is open from the Settings tab after the modes. */
	settingsOpen: boolean;
	onOpenSettings: () => void;
	placement?: TabNavProps['placement'];
	className?: string;
}

// The Upgrades side's tab strip: one tab per batch mode, then Settings, in the place the single sim's tabs take. It has
// its own `Tabs.Root` with no panels: every mode shares the one batch pane, and Settings opens the single sim's pane.
export const BulkModeTabsView = ({ modes, current, onPick, settingsOpen, onOpenSettings, placement = 'top', className }: BulkModeTabsViewProps) => {
	const tooltipId = useId();
	return (
		<Tabs.Root
			className="contents"
			value={settingsOpen ? SETTINGS_ID : tabId(current)}
			onValueChange={next => (next === SETTINGS_ID ? onOpenSettings() : onPick(modes.find(mode => tabId(mode) === next) ?? current))}>
			<TabNav
				variant="sim"
				placement={placement}
				className={className}
				testId="bulk-mode-tabs"
				tabs={[
					...modes.map(mode => ({
						id: tabId(mode),
						label: i18n.t(`bulk_tab.modes.${mode}.label`),
						renderTab: (tab: ReactElement) => cloneElement(tab, tooltipAnchorProps(tooltipId, i18n.t(`bulk_tab.modes.${mode}.description`))),
					})),
					{ id: SETTINGS_ID, label: i18n.t('settings_tab.title') },
				]}
			/>
			<Tooltip id={tooltipId} place={placement === 'bottom' ? 'top' : 'bottom'} />
		</Tabs.Root>
	);
};

export const BulkModeTabs = ({
	settingsOpen,
	onOpenSettings,
	placement,
	className,
}: Pick<BulkModeTabsViewProps, 'settingsOpen' | 'onOpenSettings' | 'placement' | 'className'>) => {
	const player = usePlayer();
	const activate = useActivateTab();
	const { powerTools, runMode } = useBulkMode();
	return (
		<BulkModeTabsView
			modes={bulkMenuModes(powerTools)}
			current={runMode}
			onPick={mode => {
				setBulkMode(player, mode);
				if (settingsOpen) activate(BULK_TAB_ID);
			}}
			settingsOpen={settingsOpen}
			onOpenSettings={onOpenSettings}
			placement={placement}
			className={className}
		/>
	);
};
