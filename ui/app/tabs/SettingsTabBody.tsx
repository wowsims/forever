import { Tabs } from '@base-ui/react/tabs';
import { EncounterPicker, SavedEncounter, TargetsPicker } from '@features/encounter';
import { SelectorModal } from '@features/gear/components/SelectorModal';
import { OpenSelectorModalContext, useSelectorModalState } from '@features/gear/hooks/useSelectorModal';
import { inputPicked } from '@features/inputs/components/ConnectedIconEnumPicker';
import {
	BuffSection,
	ConsumesFilters,
	ConsumesPicker,
	CustomSection,
	OtherSettings,
	PlayerSettings,
	RaidBuffs,
	SavedSettings,
	type SettingsCardId,
	SettingsCards,
	useSettingsCards,
} from '@features/settings';
import * as BuffDebuffInputs from '@features/settings/model/buffs_debuffs';
import { cardTitle, settingsCardIds } from '@features/settings/model/card_summaries';
import { splitOtherInputs } from '@features/settings/model/other_inputs';
import { SETTINGS_GROUPS } from '@features/settings/model/settings_groups';
import { applyOwnerClassLabels, relevantStatOptions, type RenderableStatOptions, statOptionScope } from '@features/settings/model/stat_options';
import { StatFilterPopover, useStatFilter } from '@features/stat-filters';
import i18n from '@i18n/config';
import { PresetConfigurationCategory } from '@sim/constants/preset_categories';
import { usePlayer, useSimHost, useSpecConfig } from '@sim/context/SimHostContext';
import { useSimReady } from '@sim/hooks/useSimReady';
import { useStoreField } from '@sim/hooks/useStoreField';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import type { Player } from '@sim/player/player';
import { statSetsOf } from '@sim/proto/stats';
import type { InputConfig } from '@sim/spec_config';
import { memoLast } from '@sim/utils/misc';
import { Button } from '@ui-kit/Button';
import { ContentBlock } from '@ui-kit/ContentBlock';
import { useMediumLayout } from '@ui-kit/hooks/useMediumLayout';
import { useStickyToolbar } from '@ui-kit/hooks/useStickyToolbar';
import { Icon } from '@ui-kit/Icon';
import { TabPanelColumns } from '@ui-kit/TabPanelColumns';
import { findScrollParent } from '@ui-kit/utils/dom';
import clsx from 'clsx';
import { type ReactNode, type RefObject, useMemo, useRef, useState } from 'react';
import { flushSync } from 'react-dom';
import { useMeasure } from 'react-use';
import { useStore } from 'zustand';

import { trackPageView } from '../../tracking/utils';
import { PresetConfigurationPicker } from '../PresetConfigurationPicker';

const BUFF_OPTIONS = [...BuffDebuffInputs.BUFFS_CONFIG, ...BuffDebuffInputs.PARTY_BUFFS_CONFIG];
const DEBUFF_OPTIONS = [...BuffDebuffInputs.DEBUFFS_CONFIG, ...BuffDebuffInputs.DEBUFFS_MISC_CONFIG];

const anyOffered = (list: ReadonlyArray<RenderableStatOptions>, player: Player<any>) =>
	list.some(option => !option.config.keptBy || inputPicked(option.config, player));

// Whether any option is offered, worked out again only when the raid slice, the player's slice or the list changes. An
// option's value is read from those two slices.
const useAnyOffered = (list: ReadonlyArray<RenderableStatOptions>, player: Player<any>) => {
	const [offered] = useState(() => memoLast<boolean>());
	return useStore(player.sim.store, state => offered([state.raid, state.players[player.storeKey], list], () => anyOffered(list, player)));
};

const SETTINGS_PRESETS = [PresetConfigurationCategory.Settings];
const ENCOUNTER_PRESETS = [PresetConfigurationCategory.Encounter];
// One list for the Encounter card, as a build that sets both the settings and the encounter would show in each list otherwise.
const SETTINGS_AND_ENCOUNTER_PRESETS = [PresetConfigurationCategory.Settings, PresetConfigurationCategory.Encounter];

/** The settings presets of every card, which the narrow screen's presets dialog shows. */
export const SettingsPresets = () => (
	<>
		<PresetConfigurationPicker categories={SETTINGS_PRESETS} />
		{SETTINGS_GROUPS.map(group => (
			<SavedSettings key={group} group={group} />
		))}
	</>
);

/** The encounter presets of the Encounter card, which the narrow screen's presets dialog shows. */
export const EncounterPresets = () => (
	<>
		<PresetConfigurationPicker categories={ENCOUNTER_PRESETS} />
		<SavedEncounter />
	</>
);

// The tank inputs a spec lists, at least one of them, as a block that shows while one of its rows does.
const TankSettings = ({ inputs }: { inputs: ReadonlyArray<InputConfig<Player<any>>> }) => {
	const player = usePlayer();
	const fields = inputs.flatMap(input => input.storeField ?? []);
	const shown = useStoreSubscribe(useStoreField(fields)!, () => inputs.some(input => !input.showWhen || input.showWhen(player)));
	if (!shown) return null;
	return (
		<ContentBlock rootDataAttributes={{ 'data-block': 'tank-settings' }} config={{ header: { title: i18n.t('settings_tab.tank.title') } }}>
			<OtherSettings inputs={inputs} itemSlots={[]} />
		</ContentBlock>
	);
};

// The character besides its gear and talents: the player, the spec's own sections and its other settings.
const CharacterBlocks = () => {
	const config = useSpecConfig();
	const itemSwapSlots = config.itemSwapSlots || [];
	const { other } = splitOtherInputs(config.otherInputs.inputs);
	const hasOtherSettings = other.length > 0 || itemSwapSlots.length > 0;
	const selector = useSelectorModalState();
	// With simulation disabled, only sections that change the character's stats are shown.
	const sections = useSimHost().simDisabled ? [] : (config.sections ?? []);

	return (
		<OpenSelectorModalContext value={selector.openTab}>
			<ContentBlock rootDataAttributes={{ 'data-block': 'player-settings' }} config={{ header: { title: i18n.t('settings_tab.player.title') } }}>
				<PlayerSettings iconInputs={config.playerIconInputs} inputs={config.playerInputs?.inputs ?? []} />
			</ContentBlock>
			{sections.map(section => (
				<CustomSection key={section.id} section={section} />
			))}
			{hasOtherSettings && (
				<ContentBlock rootDataAttributes={{ 'data-block': 'other-settings' }} config={{ header: { title: i18n.t('settings_tab.other.title') } }}>
					<OtherSettings inputs={other} itemSlots={itemSwapSlots} />
				</ContentBlock>
			)}
			<SelectorModal state={selector} id="item-swap-selector-modal" rail={false} />
		</OpenSelectorModalContext>
	);
};

// The fight, and beside it its targets, each one's level, mob type and defenses, with the tank inputs under them.
const EncounterBlocks = () => {
	const host = useSimHost();
	const config = useSpecConfig();
	const { encounter } = splitOtherInputs(config.otherInputs.inputs);

	return (
		<>
			<ContentBlock rootDataAttributes={{ 'data-block': 'encounter-settings' }} config={{ header: { title: i18n.t('settings_tab.encounter.title') } }}>
				<EncounterPicker showExecuteProportion={config.encounterPicker.showExecuteProportion} />
			</ContentBlock>
			<TabPanelColumns.Col>
				<ContentBlock
					rootDataAttributes={{ 'data-block': 'targets-settings' }}
					config={{ header: { title: i18n.t('settings_tab.encounter.groups.targets') } }}>
					<TargetsPicker encounter={host.sim.encounter} />
				</ContentBlock>
				{encounter.length > 0 && <TankSettings inputs={encounter} />}
			</TabPanelColumns.Col>
		</>
	);
};

// From this width the consumables split into two columns, each option on a line of its own.
const SPLIT_WIDTH = 512;

const ConsumablesBlock = () => {
	const gearPlanner = useSimHost().simDisabled;
	const [consumesRef, { width }] = useMeasure<HTMLDivElement>();
	// A hidden group measures 0, so the last width it was laid out at stands until it shows again.
	const [laidOut, setLaidOut] = useState(0);
	if (width && width !== laidOut) setLaidOut(width);

	return (
		<ContentBlock
			rootDataAttributes={{ 'data-block': 'consumes-settings' }}
			config={{ header: { title: i18n.t('settings_tab.consumables.title') } }}
			headerChildren={<ConsumesFilters />}>
			<div ref={consumesRef}>
				<ConsumesPicker encounterConsumes={!gearPlanner} split={laidOut >= SPLIT_WIDTH} />
			</div>
		</ContentBlock>
	);
};

// The buff, party buff and debuff sections, apart from the rest of the tab so a filter write re-renders only them.
const BuffSections = () => {
	const gearPlanner = useSimHost().simDisabled;
	const config = useSpecConfig();
	const player = usePlayer();

	const buffScope = useMemo(() => statOptionScope(BUFF_OPTIONS, config), [config]);
	const debuffScope = useMemo(() => statOptionScope(DEBUFF_OPTIONS, config), [config]);
	const buffFilter = useStatFilter('buffs', buffScope);
	const debuffFilter = useStatFilter('debuffs', debuffScope);

	const options = useMemo(() => {
		const buffStats = statSetsOf(buffFilter.shown).stats;
		const debuffStats = statSetsOf(debuffFilter.shown).stats;
		return {
			buffs: applyOwnerClassLabels(relevantStatOptions(BuffDebuffInputs.BUFFS_CONFIG, config, buffStats), player),
			partyBuffs: applyOwnerClassLabels(relevantStatOptions(BuffDebuffInputs.PARTY_BUFFS_CONFIG, config, buffStats), player),
			debuffs: applyOwnerClassLabels(relevantStatOptions(BuffDebuffInputs.DEBUFFS_CONFIG, config, debuffStats), player),
			debuffsMisc: applyOwnerClassLabels(relevantStatOptions(BuffDebuffInputs.DEBUFFS_MISC_CONFIG, config, debuffStats), player),
		};
	}, [config, player, buffFilter.shown, debuffFilter.shown]);

	// A kept option counts as offered only while it is picked.
	const offersBuffs = useAnyOffered(options.buffs, player);
	const offersPartyBuffs = useAnyOffered(options.partyBuffs, player);
	const offersDebuffs = useAnyOffered(options.debuffs, player);

	return (
		<>
			<BuffSection
				section="raid_buffs"
				empty={!offersBuffs}
				filter={<StatFilterPopover {...buffFilter} ariaLabel={i18n.t('stat_filters.triggers.buffs')} testId="buffs-filter" />}>
				<RaidBuffs options={options.buffs} miscOptions={[]} />
			</BuffSection>
			{(offersPartyBuffs || !gearPlanner) && (
				<TabPanelColumns.Col>
					{offersPartyBuffs && (
						<BuffSection section="party_buffs" empty={false}>
							<RaidBuffs options={options.partyBuffs} miscOptions={[]} />
						</BuffSection>
					)}
					{!gearPlanner && (
						<BuffSection
							section="debuffs"
							empty={!offersDebuffs}
							filter={<StatFilterPopover {...debuffFilter} ariaLabel={i18n.t('stat_filters.triggers.debuffs')} testId="debuffs-filter" />}>
							<RaidBuffs options={options.debuffs} miscOptions={options.debuffsMisc} />
						</BuffSection>
					)}
				</TabPanelColumns.Col>
			)}
		</>
	);
};

// Elements, not components: the same element each time, so opening a card does not re-render every group's rows.
const GROUPS: Record<SettingsCardId, { blocks: ReactNode; testId?: string }> = {
	character: { blocks: <CharacterBlocks /> },
	encounter: { blocks: <EncounterBlocks /> },
	consumables: { blocks: <ConsumablesBlock /> },
	buffs: { blocks: <BuffSections />, testId: 'buff-settings' },
};

// Over the one group a phone shows: the way back to the cards, and what the group's card sums up.
const BackBar = ({ summary, onBack, button }: { summary: string; onBack: () => void; button: RefObject<HTMLButtonElement | null> }) => {
	const { ref, stuck, className } = useStickyToolbar<HTMLDivElement>();
	return (
		<div ref={ref} className={clsx('items-center justify-between gap-4 py-2', className)} data-testid="settings-back" data-stuck={stuck ? '' : undefined}>
			<Button ref={button} variant="outline-primary" size="sm" className="shrink-0" onClick={onBack}>
				<Icon name="chevron-left" />
				{i18n.t('settings_tab.cards.back')}
			</Button>
			<span className="truncate text-xs text-muted">{summary}</span>
		</div>
	);
};

interface CardRowProps {
	shown: SettingsCardId | null;
	lastUsed: Partial<Record<SettingsCardId, string>>;
	wide: boolean;
	onOpen: (id: SettingsCardId) => void;
	onBack: () => void;
}

// The cards follow every setting, so they stand apart from the groups, which would re-render with them otherwise.
const CardRow = ({ shown, lastUsed, wide, onOpen, onBack }: CardRowProps) => {
	const cards = useSettingsCards(lastUsed);
	const group = wide ? undefined : cards.find(card => card.id === shown);
	const row = useRef<HTMLDivElement>(null);
	const backButton = useRef<HTMLButtonElement>(null);
	// A phone would keep its scroll position through the swap, and open a group past its top.
	const scrollToTop = () => {
		const scroller = findScrollParent(row.current!);
		if (scroller) scroller.scrollTop = 0;
	};
	// On a phone the pressed control goes away with the swap, so the focus moves to the way back, or to the card just left.
	const openStacked = (id: SettingsCardId) => {
		flushSync(() => onOpen(id));
		scrollToTop();
		backButton.current?.focus({ preventScroll: true });
	};
	const back = () => {
		flushSync(onBack);
		scrollToTop();
		row.current?.querySelector<HTMLElement>(`[data-card="${shown}"]`)?.focus({ preventScroll: true });
	};
	return (
		<>
			{group && <BackBar summary={group.lines[0]} onBack={back} button={backButton} />}
			{/* Hidden beside a phone's group, not unmounted: the tour goes from one group to the next by its card. */}
			<div ref={row} className="w-full lg:max-xxl:mb-2" hidden={!!group}>
				<SettingsCards cards={cards} open={shown} onOpen={openStacked} stacked={!wide} />
			</div>
		</>
	);
};

/**
 * Everything about the character besides gear and talents, by group: a card for each sums it up and opens it. From `md`
 * up one group always shows, under the cards. A phone lands on the cards alone, and a group takes their place.
 */
export const SettingsTabBody = () => {
	const gearPlanner = useSimHost().simDisabled;
	const ready = useSimReady();
	const wide = useMediumLayout();
	const [open, setOpen] = useState<SettingsCardId | null>(null);
	// The entry last loaded or saved in each card, which its tag prefers.
	const [lastUsed, setLastUsed] = useState<Partial<Record<SettingsCardId, string>>>({});

	const groups = settingsCardIds(gearPlanner);
	const shown = open && groups.includes(open) ? open : wide ? 'character' : null;
	const openGroup = (id: SettingsCardId) => {
		if (id === shown) return;
		setOpen(id);
		trackPageView(cardTitle(id, gearPlanner), `settings-tab/${id}`);
	};
	const onUse = (name: string) => shown && setLastUsed(used => ({ ...used, [shown]: name }));

	return (
		<Tabs.Root className="contents" value={shown} onValueChange={openGroup}>
			<CardRow shown={shown} lastUsed={lastUsed} wide={wide} onOpen={openGroup} onBack={() => setOpen(null)} />
			{/* Beside a phone's cards the column is empty, and would still take a gap. */}
			<TabPanelColumns.Left variant="stacked" className={shown ? undefined : 'hidden'}>
				{groups.map(id => {
					const { blocks, testId } = GROUPS[id];
					return (
						// `keepMounted`: a row zeroes a pick that no longer fits and gives it back later, whichever group shows.
						<Tabs.Panel
							key={id}
							value={id}
							keepMounted
							hidden={id !== shown}
							className="grid grid-cols-auto-fit-220 gap-section max-lg:flex max-lg:flex-col"
							data-testid={testId}
							// A phone's cards are no tabs, so its group is no tab panel.
							{...(!wide && { role: 'region', 'aria-label': cardTitle(id, gearPlanner) })}>
							{ready && blocks}
						</Tabs.Panel>
					);
				})}
			</TabPanelColumns.Left>
			<TabPanelColumns.Right testId="settings-presets">
				{/* Hidden beside a phone's group, not unmounted, so a loaded build's chip keeps its mark as it does on a wide screen. */}
				<div className="contents" hidden={!wide && !!shown}>
					<PresetConfigurationPicker categories={shown === 'encounter' ? SETTINGS_AND_ENCOUNTER_PRESETS : SETTINGS_PRESETS} />
				</div>
				{shown === 'encounter' && <SavedEncounter onUse={onUse} />}
				{shown && shown !== 'encounter' && <SavedSettings key={shown} group={shown} onUse={onUse} />}
			</TabPanelColumns.Right>
		</Tabs.Root>
	);
};
