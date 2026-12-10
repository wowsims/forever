import { useToggleCondition } from '@features/encounter/hooks/useToggleCondition';
import type { VersusEffect } from '@generated/proto/api';
import { type AreaType, CreatureFamily, type Target } from '@generated/proto/common';
import type { UIItem } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { translateCreatureFamily, translateMobType } from '@i18n/localization';
import { useSim } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { targetMobType } from '@sim/proto/target';
import { encounterAreaTypes, isTerrain } from '@sim/raid/encounter';
import { PillButton } from '@ui-kit/Pill';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { Fragment, useId, useState } from 'react';
import { useStore } from 'zustand';
import { useShallow } from 'zustand/react/shallow';

import { hasHover } from '../../../../shared/pointer';
import {
	conditionName,
	itemVersusChips,
	namesVersus,
	toggleHint,
	VERSUS_PRESSED,
	VERSUS_TONES,
	type VersusChip,
	type VersusCondition,
	versusEffectFactor,
	versusEffectValues,
	type VersusState,
	versusStatLines,
} from '../../model/versus_state';

// A family chip names a target by its family, or by its mob type when it has none.
const targetName = (chip: VersusChip, target: Target) =>
	chip.kind === 'family' && target.creatureFamily !== CreatureFamily.CreatureFamilyUnknown
		? translateCreatureFamily(target.creatureFamily)
		: translateMobType(targetMobType(target));

const valueLines = (chip: VersusChip, item: UIItem, versusEffects: ReadonlyArray<VersusEffect>): Array<string> => {
	const scaling = item.scalingOptions[0];
	const stats =
		chip.kind === 'mobType'
			? (scaling?.mobTypeStats ?? []).filter(entry => entry.mobTypes.includes(chip.value)).map(entry => entry.stats)
			: chip.kind === 'area'
				? (scaling?.areaStats ?? []).filter(entry => entry.areaType === chip.value).map(entry => entry.stats)
				: [];
	const effects = versusEffects.filter(effect => effect.itemId === item.id && versusEffectValues(effect, chip.kind).includes(chip.value));
	return [...stats.flatMap(versusStatLines), ...effects.map(versusEffectFactor)];
};

const reasonLine = (chip: VersusChip, targets: ReadonlyArray<Target>): string => {
	if (chip.kind === 'area') {
		return i18n.t(`gear_tab.versus.${chip.state === 'on' ? 'active' : 'inactive'}_${isTerrain(chip.value) ? 'area' : 'setting'}`, {
			area: conditionName(chip),
		});
	}
	if (chip.state === 'partial') return i18n.t('gear_tab.versus.active_some', { matched: chip.matched, total: chip.total });
	if (!targets.length) return i18n.t('gear_tab.versus.no_targets');
	const listed =
		targets.length === 1
			? targetName(chip, targets[0])
			: targets.map((target, index) => i18n.t('gear_tab.versus.target', { name: targetName(chip, target), number: index + 1 })).join(', ');
	return i18n.t(`gear_tab.versus.${chip.state === 'on' ? 'active_targets' : 'inactive_targets'}`, { count: targets.length, targets: listed });
};

export interface VersusChipsViewProps {
	item: UIItem;
	targets: ReadonlyArray<Target>;
	areaTypes: ReadonlyArray<AreaType>;
	/** The sim's factors for the worn items, matched to `item` by id. An item not worn has none. */
	versusEffects: ReadonlyArray<VersusEffect>;
	onToggle: (condition: VersusCondition, state: VersusState) => void;
}

export const VersusChipsView = ({ item, targets, areaTypes, versusEffects, onToggle }: VersusChipsViewProps) => {
	const tooltipId = useId();
	const [openId, setOpenId] = useState<string>();
	const chips = itemVersusChips(item, targets, areaTypes);
	if (!chips.length) return null;

	return (
		<span className="relative z-1 flex flex-wrap gap-1">
			{chips.map((chip, index) => {
				const id = `${tooltipId}-${index}`;
				const name = conditionName(chip);
				const values = valueLines(chip, item, versusEffects);
				const reason = reasonLine(chip, targets);
				const hint = toggleHint(chip, chip.state);
				const title =
					chip.kind !== 'area'
						? i18n.t('sidebar.character_stats.versus.against', { target: name })
						: isTerrain(chip.value)
							? i18n.t('sidebar.character_stats.versus.in_area', { area: name })
							: name;
				return (
					<Fragment key={`${chip.kind}-${chip.value}`}>
						<PillButton
							tone={VERSUS_TONES[chip.state]}
							size="xs"
							rounded="xs"
							className="ui-versus-chip"
							aria-pressed={VERSUS_PRESSED[chip.state]}
							// A tap opens the tooltip, so without hover only a tap on the open chip toggles.
							onClick={() => (hasHover() || openId === id) && onToggle(chip, chip.state)}
							data-state={chip.state}
							aria-describedby={`${id}-text`}
							testId="gear-versus-chip"
							{...tooltipAnchorProps(id)}>
							{chip.state === 'partial' ? i18n.t('gear_tab.versus.partial', { name, matched: chip.matched, total: chip.total }) : name}
						</PillButton>
						<span id={`${id}-text`} className="sr-only">
							{[...values, reason, hint].join('. ')}
						</span>
						<Tooltip
							id={id}
							align="start"
							staysOnClick
							onOpenChange={open => setOpenId(current => (open ? id : current === id ? undefined : current))}
							content={
								<div className="flex flex-col gap-1">
									<span className="font-semibold">{title}</span>
									{values.map((line, at) => (
										<span key={at}>{line}</span>
									))}
									<span className="text-muted">{reason}</span>
									<span className="text-muted">{hint}</span>
								</div>
							}
						/>
					</Fragment>
				);
			})}
		</span>
	);
};

export interface VersusChipsProps {
	item: UIItem;
}

const ConnectedVersusChips = ({ item }: VersusChipsProps) => {
	const sim = useSim();
	const targets = useStore(sim.store, state => state.encounter.targets);
	const areaTypes = useStore(
		sim.store,
		useShallow(state => encounterAreaTypes(state.encounter)),
	);
	const { versusEffects } = usePlayerStore('currentStats');
	const toggle = useToggleCondition();
	return <VersusChipsView item={item} targets={targets} areaTypes={areaTypes} versusEffects={versusEffects} onToggle={toggle} />;
};

// The check comes before the store reads, so an item naming nothing adds no subscription to a gear cell or list row.
export const VersusChips = ({ item }: VersusChipsProps) => (namesVersus(item) ? <ConnectedVersusChips item={item} /> : null);
