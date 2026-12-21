import { inputPicked } from '@features/inputs/components/ConnectedIconEnumPicker';
import { BuffSection, ConsumesFilters, ConsumesPicker, RaidBuffs } from '@features/settings';
import * as BuffDebuffInputs from '@features/settings/model/buffs_debuffs';
import { applyOwnerClassLabels, relevantStatOptions, type RenderableStatOptions, statOptionScope } from '@features/settings/model/stat_options';
import { StatFilterPopover, useStatFilter } from '@features/stat-filters';
import i18n from '@i18n/config';
import { usePlayer, useSimHost, useSpecConfig } from '@sim/context/SimHostContext';
import { useSimReady } from '@sim/hooks/useSimReady';
import type { Player } from '@sim/player/player';
import { statSetsOf } from '@sim/proto/stats';
import { memoLast } from '@sim/utils/misc';
import { ContentBlock } from '@ui-kit/ContentBlock';
import { TabPanelColumns } from '@ui-kit/TabPanelColumns';
import { useMemo, useState } from 'react';
import { useMeasure } from 'react-use';
import { useStore } from 'zustand';

import { SettingsPresets } from './SettingsTabBody';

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

// The buff, party buff and debuff sections, apart from the rest of the tab so a filter write re-renders only them.
const BuffSections = ({ gearPlanner }: { gearPlanner: boolean }) => {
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
		</>
	);
};

// From this width the consumables split into two columns, each option on a line of its own.
const SPLIT_WIDTH = 512;

export const BuffsTabBody = () => {
	const ready = useSimReady();
	// With simulation disabled, only sections that change the character's stats are shown.
	const gearPlanner = useSimHost().simDisabled;
	const [consumesRef, { width }] = useMeasure<HTMLDivElement>();

	return (
		<>
			<TabPanelColumns.Left>
				<TabPanelColumns.Col>
					{ready && (
						<ContentBlock
							rootDataAttributes={{ 'data-block': 'consumes-settings' }}
							config={{ header: { title: i18n.t('settings_tab.consumables.title') } }}
							headerChildren={<ConsumesFilters />}>
							<div ref={consumesRef}>
								<ConsumesPicker encounterConsumes={!gearPlanner} split={width >= SPLIT_WIDTH} />
							</div>
						</ContentBlock>
					)}
				</TabPanelColumns.Col>
				<TabPanelColumns.Col testId="buff-settings">{ready && <BuffSections gearPlanner={gearPlanner} />}</TabPanelColumns.Col>
			</TabPanelColumns.Left>
			<TabPanelColumns.Right testId="buffs-presets">
				<SettingsPresets />
			</TabPanelColumns.Right>
		</>
	);
};
