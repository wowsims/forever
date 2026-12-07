import { Tabs } from '@base-ui/react/tabs';
import { BulkModeTabs } from '@features/bulk/components/BulkModeTabs';
import { BULK_TAB_ID, OpenSettingsContext, SETTINGS_TAB_ID, TabActivationContext } from '@features/hooks/useActivateTab';
import i18n from '@i18n/config';
import { childProps } from '@ui-kit/child_props';
import { Icon } from '@ui-kit/Icon';
import { TabNav, type TabNavProps } from '@ui-kit/TabNav';
import { ToggleGroup } from '@ui-kit/ToggleGroup';
import clsx from 'clsx';
import { createContext, type ReactNode, use, useCallback, useMemo, useState } from 'react';

import { trackPageView } from '../tracking/utils';
import type { SimTabDefProps } from './SimTabDef';

export interface SimTabsProps {
	defs: ReactNode;
	children: ReactNode;
}

interface SimTabsListContextValue {
	tabs: ReadonlyArray<SimTabDefProps>;
	/** Every tab but the batch tab, which the side switch opens. */
	singleTabs: ReadonlyArray<SimTabDefProps>;
	openUpgradesSettings: () => void;
}

const SimTabsListContext = createContext<SimTabsListContextValue | null>(null);
const SimActiveTabContext = createContext<string | null>(null);
const SimSideContext = createContext<SimSide>('single');
// The single sim tab open before the Upgrades side, which the switch returns to.
const SimLastSingleTabContext = createContext<string | null>(null);

/** The open tab's id, apart from the list so that a tab change re-renders only what follows it. */
export const useActiveSimTab = () => use(SimActiveTabContext);

/** Single sim or Upgrades: the Upgrades side is the batch tab and the Settings tab its strip opens, every other tab is the single sim's. */
export type SimSide = 'single' | 'upgrades';

const useSimSide = () => use(SimSideContext);

/** Renders its children on one side only, and unmounts them on the other. */
export const SimSideOnly = ({ side, children }: { side: SimSide; children: ReactNode }) => (useSimSide() === side ? children : null);

/** Whether `side` is the closed one, for a part that stays mounted on both sides and hides. */
export const useSideHidden = (side: SimSide) => useSimSide() !== side;

// `Tabs.Root` mounts with no `defs` at all (before a host exists) and keeps mounting through every later
// render: swapping it out for a plain fragment on the render `defs` first arrives would remount the sidebar,
// the header and `main`.
export const SimTabs = ({ defs, children }: SimTabsProps) => {
	const [activeId, setActiveId] = useState<string | null>(null);
	const [lastSingleId, setLastSingleId] = useState<string | null>(null);
	const [upgradesSettings, setUpgradesSettings] = useState(false);
	const tabs = useMemo(() => childProps<SimTabDefProps>(defs), [defs]);
	// With no tabs yet the value falls back to `null`, not `undefined`, so `Tabs.Root` is controlled from its first render.
	const value = tabs.find(tab => tab.id === activeId)?.id ?? tabs[0]?.id ?? null;
	const side: SimSide = value === BULK_TAB_ID || (upgradesSettings && value === SETTINGS_TAB_ID) ? 'upgrades' : 'single';

	// Base UI fires `onValueChange` for a user interaction only, so a pane opening a sibling tab
	// reports the page view through here instead. Stable, so a shell re-render unrelated to the tabs
	// does not re-render every mounted pane through `TabActivationContext`.
	const track = useCallback((id: string) => trackPageView(tabs.find(tab => tab.id === id)?.title ?? id, id), [tabs]);
	const activate = useCallback(
		(id: string) => {
			setActiveId(id);
			setUpgradesSettings(false);
			if (id !== BULK_TAB_ID) setLastSingleId(id);
			track(id);
		},
		[track],
	);
	// Settings from the Upgrades strip: the side stays Upgrades, and Single sim does not return to it.
	const openUpgradesSettings = useCallback(() => {
		setActiveId(SETTINGS_TAB_ID);
		setUpgradesSettings(true);
		track(SETTINGS_TAB_ID);
	}, [track]);
	const openSettings = useCallback(() => (side === 'upgrades' ? openUpgradesSettings() : activate(SETTINGS_TAB_ID)), [side, openUpgradesSettings, activate]);

	const listContextValue = useMemo(
		() => ({ tabs, singleTabs: tabs.filter(tab => tab.id !== BULK_TAB_ID), openUpgradesSettings }),
		[tabs, openUpgradesSettings],
	);

	return (
		<TabActivationContext value={activate}>
			<OpenSettingsContext value={openSettings}>
				<Tabs.Root className="contents" value={value} onValueChange={next => activate(String(next))}>
					<SimTabsListContext value={listContextValue}>
						<SimActiveTabContext value={value}>
							<SimSideContext value={side}>
								<SimLastSingleTabContext value={lastSingleId}>{children}</SimLastSingleTabContext>
							</SimSideContext>
						</SimActiveTabContext>
					</SimTabsListContext>
				</Tabs.Root>
			</OpenSettingsContext>
		</TabActivationContext>
	);
};

export interface SimTabsStripProps {
	placement?: TabNavProps['placement'];
	className?: string;
}

// Single sim or Upgrades. The strip leaves the batch tab out, so this switch opens it.
// It sits at the top of the sidebar. In the dock it shrinks to two icons at the start of the tab row.
export const SimSideSwitch = ({ dock = false, className }: { dock?: boolean; className?: string }) => {
	const list = use(SimTabsListContext);
	const activate = use(TabActivationContext);
	const side = useSimSide();
	const lastSingle = use(SimLastSingleTabContext);
	const singleTabs = list?.singleTabs ?? [];
	if (!singleTabs.length || singleTabs.length === list?.tabs.length) return null;
	const singleTabId = lastSingle ?? singleTabs[0].id;
	const label = (value: SimSide, icon: 'user' | 'arrow-up') =>
		dock ? <Icon name={icon} title={i18n.t(`sim_sides.${value}`)} /> : i18n.t(`sim_sides.${value}`);
	return (
		<ToggleGroup<SimSide>
			className={clsx(dock ? 'mx-2 shrink-0 self-center' : 'flex w-full *:flex-1', className)}
			size="sm"
			aria-label={i18n.t('sim_sides.label')}
			testId="sim-side-switch"
			options={[
				{ value: 'single', label: label('single', 'user') },
				{ value: 'upgrades', label: label('upgrades', 'arrow-up') },
			]}
			value={side}
			onChange={next => activate(next === 'upgrades' ? BULK_TAB_ID : singleTabId)}
		/>
	);
};

export const SimTabsStrip = ({ placement, className }: SimTabsStripProps) => {
	const list = use(SimTabsListContext);
	const side = useSimSide();
	const activeId = use(SimActiveTabContext);
	if (!list?.tabs.length) return null;
	const dock = placement === 'bottom';
	const strip = (
		<>
			{dock && <SimSideSwitch dock />}
			{side === 'upgrades' && (
				<BulkModeTabs
					settingsOpen={activeId === SETTINGS_TAB_ID}
					onOpenSettings={list.openUpgradesSettings}
					placement={placement}
					className={dock ? 'min-w-0 flex-1' : undefined}
				/>
			)}
			{side === 'single' && (
				<TabNav
					variant="sim"
					placement={placement}
					className={dock ? 'min-w-0 flex-1' : className}
					testId="sim-tabs"
					tabs={list.singleTabs.map(tab => ({ id: tab.id, label: tab.title, badge: tab.badge }))}
				/>
			)}
		</>
	);
	// The dock has a fixed height for one tab row, so the switch and the tabs share it.
	return dock ? <div className={clsx('flex items-stretch', className)}>{strip}</div> : strip;
};

export const SimTabsPanels = () => {
	const list = use(SimTabsListContext);
	if (!list?.tabs.length) return null;
	return (
		<>
			{list.tabs.map(tab => (
				// `keepMounted`: every pane is built once and three of them read the live document, so none may be unmounted.
				<Tabs.Panel
					key={tab.id}
					value={tab.id}
					keepMounted
					className="max-w-full grow pt-6 opacity-100 transition-opacity duration-150 ease-linear data-starting-style:opacity-0 max-lg:pt-4"
					data-testid="sim-tab-panel">
					{tab.children}
				</Tabs.Panel>
			))}
		</>
	);
};
