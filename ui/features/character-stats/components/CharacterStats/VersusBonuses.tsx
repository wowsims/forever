import { useToggleCondition } from '@features/encounter/hooks/useToggleCondition';
import { zoneConsumables } from '@features/encounter/model/condition_bonuses';
import {
	areaState,
	conditionName,
	familyState,
	mobTypeState,
	toggleHint,
	VERSUS_PRESSED,
	VERSUS_TONES,
	type VersusCondition,
	versusEffectFactor,
	versusEffectValues,
	versusFactorText,
	type VersusMatch,
	type VersusState,
	zoneState,
} from '@features/gear/model/versus_state';
import type { MobTypeBonusSource, PlayerStats, VersusEffect } from '@generated/proto/api';
import type { AreaType, Stat, Target } from '@generated/proto/common';
import type { Consumable } from '@generated/proto/db';
import i18n from '@i18n/config';
import { translateStat } from '@i18n/localization';
import { useSim } from '@sim/context/SimHostContext';
import { useActionId } from '@sim/hooks/useActionId';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { ActionId } from '@sim/proto/action_id';
import { signedStatAmount } from '@sim/proto/stats';
import { encounterAreaTypes, isTerrain } from '@sim/raid/encounter';
import { AccordionItem } from '@ui-kit/Accordion';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { PillButton } from '@ui-kit/Pill';
import { Table, TableCell, TableHeaderCell, TableRow } from '@ui-kit/Table';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import { WowheadIcon } from '@ui-kit/WowheadIcon';
import clsx from 'clsx';
import { useId, useMemo, useState } from 'react';
import { useStore } from 'zustand';
import { useShallow } from 'zustand/react/shallow';

export type VersusBonusSet = Pick<PlayerStats, 'mobTypeBonuses' | 'areaStats' | 'versusEffects'>;

export interface VersusBonusesViewProps {
	bonuses: VersusBonusSet;
	targets: ReadonlyArray<Target>;
	areaTypes: ReadonlyArray<AreaType>;
	/** The chosen consumables that grant stats in some zones, with the encounter's zone and each zone's name and parent. */
	zones: {
		consumables: ReadonlyArray<Consumable>;
		zoneId: number;
		zoneOf: (zoneId: number) => { name: string; parentZoneId: number };
	};
	onToggle: (condition: VersusCondition, state: VersusState) => void;
}

interface VersusLine {
	key: string;
	/** The source a line names by its icon and name. An area's stat line sums its items and has none. */
	actionId?: ActionId;
	/** The name shown in place of the source's own, or the stat an area line sums. */
	label?: string;
	/** What the line gives, one entry per stat or factor. */
	values: Array<string>;
}

interface VersusGroup {
	key: string;
	condition: VersusCondition;
	match: VersusMatch;
	/** What the state pill speaks of: the targets, the terrain or an encounter setting. */
	on: 'targets' | 'area' | 'setting';
	lines: Array<VersusLine>;
}

const stateText = ({ match, on }: VersusGroup) =>
	match.state === 'partial'
		? i18n.t('sidebar.character_stats.versus.state_partial', { matched: match.matched, total: match.total })
		: i18n.t(`sidebar.character_stats.versus.${on === 'targets' ? 'state_' : `state_${on}_`}${match.state}`);

const statEntries = (stats: { [key: number]: number }): Array<[Stat, number]> => Object.entries(stats).map(([key, value]) => [Number(key) as Stat, value]);

const areaStatLines = (stats: { [key: number]: number }): Array<VersusLine> =>
	statEntries(stats).map(([stat, value]) => ({ key: `stat-${stat}`, label: translateStat(stat), values: [signedStatAmount(stat, value)] }));

const factorValues = (key: string, multiplier: number): Array<string> => (Math.abs(multiplier - 1) < 1e-9 ? [] : [versusFactorText(key, multiplier)]);

const sourceLines = (sources: Array<MobTypeBonusSource>): Array<VersusLine> =>
	sources.map(source => {
		const actionId = ActionId.fromProto(source.actionId!);
		return {
			key: `source-${actionId.equalityKey()}`,
			actionId,
			values: [
				...statEntries(source.stats).map(([stat, value]) =>
					i18n.t('sidebar.character_stats.versus.stat', { amount: signedStatAmount(stat, value), stat: translateStat(stat) }),
				),
				...factorValues('effect_damage', source.damageMultiplier),
				...factorValues('effect_crit_damage', source.critDamageMultiplier),
			],
		};
	});

// One line per source, an item or the spell of a set bonus, an enchant or a consumable, with each effect it has.
const effectLines = (effects: Array<VersusEffect>): Array<VersusLine> => {
	const lines = new Map<string, VersusLine>();
	for (const effect of effects) {
		const actionId = ActionId.fromProto(effect.source!);
		const key = `effect-${actionId.equalityKey()}`;
		const line = lines.get(key) ?? { key, actionId, label: effect.itemName || undefined, values: [] };
		line.values.push(versusEffectFactor(effect));
		lines.set(key, line);
	}
	return [...lines.values()];
};

const uniqueSorted = (values: ReadonlyArray<number>): Array<number> => [...new Set(values)].sort((a, b) => a - b);

// One group per zone the stats name, leaving out the areas inside those zones, which the database lists beside them.
const zoneGroups = ({ consumables, zoneId, zoneOf }: VersusBonusesViewProps['zones']): Array<VersusGroup> => {
	const named = consumables.flatMap(consumable =>
		consumable.zoneStats.flatMap(({ zoneIds }) => zoneIds.filter(zone => !zoneIds.includes(zoneOf(zone).parentZoneId))),
	);
	const inZones = [zoneId, zoneOf(zoneId).parentZoneId];
	return uniqueSorted(named).map(zone => ({
		key: `zone-${zone}`,
		condition: { kind: 'zone', value: zone, label: zoneOf(zone).name },
		match: zoneState(zone, inZones),
		on: 'setting',
		lines: consumables.flatMap(consumable => {
			const stats = consumable.zoneStats.filter(entry => entry.zoneIds.includes(zone)).flatMap(entry => statEntries(entry.stats));
			return stats.length
				? [
						{
							key: `zone-source-${consumable.id}`,
							actionId: ActionId.fromItemId(consumable.id),
							values: stats.map(([stat, value]) =>
								i18n.t('sidebar.character_stats.versus.stat', { amount: signedStatAmount(stat, value), stat: translateStat(stat) }),
							),
						},
					]
				: [];
		}),
	}));
};

const versusGroups = ({ bonuses, targets, areaTypes, zones }: Omit<VersusBonusesViewProps, 'onToggle'>): Array<VersusGroup> => {
	const { versusEffects } = bonuses;
	const valuesOf = (kind: VersusCondition['kind']) => versusEffects.flatMap(effect => versusEffectValues(effect, kind));
	const effectsOn = (kind: VersusCondition['kind'], value: number) =>
		effectLines(versusEffects.filter(effect => versusEffectValues(effect, kind).includes(value)));
	const mobTypeGroups = uniqueSorted([...bonuses.mobTypeBonuses.map(entry => entry.mobType), ...valuesOf('mobType')]).map((mobType): VersusGroup => ({
		key: `mob-type-${mobType}`,
		condition: { kind: 'mobType', value: mobType },
		match: mobTypeState(mobType, targets),
		on: 'targets',
		lines: [...sourceLines(bonuses.mobTypeBonuses.find(entry => entry.mobType === mobType)?.sources ?? []), ...effectsOn('mobType', mobType)],
	}));
	const familyGroups = uniqueSorted(valuesOf('family')).map((family): VersusGroup => ({
		key: `creature-family-${family}`,
		condition: { kind: 'family', value: family },
		match: familyState(family, targets),
		on: 'targets',
		lines: effectsOn('family', family),
	}));
	const areaGroups = uniqueSorted([...bonuses.areaStats.map(entry => entry.areaType), ...valuesOf('area')]).map((areaType): VersusGroup => ({
		key: `area-type-${areaType}`,
		condition: { kind: 'area', value: areaType },
		match: areaState(areaType, areaTypes),
		on: isTerrain(areaType) ? 'area' : 'setting',
		lines: [...areaStatLines(bonuses.areaStats.find(entry => entry.areaType === areaType)?.stats ?? {}), ...effectsOn('area', areaType)],
	}));
	return [...mobTypeGroups, ...familyGroups, ...areaGroups, ...zoneGroups(zones)];
};

const SourceLabel = ({ actionId, label }: { actionId: ActionId; label?: string }) => {
	const { iconUrl, name } = useActionId(actionId);
	return (
		<>
			<WowheadIcon as="div" className="size-4 flex-none border border-border" testId="character-stats-versus-source-icon" iconUrl={iconUrl} />
			{label ?? name}
		</>
	);
};

interface GroupRowsProps {
	group: VersusGroup;
	onToggle: (group: VersusGroup, byPointer: boolean) => void;
}

const GroupRows = ({ group, onToggle }: GroupRowsProps) => {
	const tooltipId = useId();
	const { condition } = group;
	const { state } = group.match;
	const name = conditionName(condition);
	const hint = toggleHint(condition, state);
	return (
		<tbody className="ui-character-stats-versus-group" data-state={state} data-testid="character-stats-versus-group">
			<TableRow className="ui-character-stats-row">
				<TableHeaderCell scope="rowgroup" colSpan={2} wrap className="ui-character-stats-label text-left font-semibold">
					<span className="flex items-center justify-between gap-2">
						{name}
						<PillButton
							tone={VERSUS_TONES[state]}
							size="xs"
							rounded="xs"
							className="shrink-0 whitespace-nowrap"
							aria-label={`${name}: ${stateText(group)}`}
							aria-description={hint}
							aria-pressed={VERSUS_PRESSED[state]}
							// A key press is a click with no detail.
							onClick={event => onToggle(group, event.detail > 0)}
							testId="character-stats-versus-state"
							{...tooltipAnchorProps(tooltipId)}>
							{stateText(group)}
						</PillButton>
						<Tooltip id={tooltipId} staysOnClick content={hint} />
					</span>
				</TableHeaderCell>
			</TableRow>
			{group.lines.map(line => (
				// One cell per line, so a long value widens its own line and not the whole table's value column.
				<TableRow key={line.key} className="ui-character-stats-row ui-character-stats-versus-line">
					<TableCell colSpan={2}>
						{/* A value too long to sit beside its source wraps below it, right aligned, so the source keeps one line. */}
						<span className="flex flex-wrap items-start gap-x-2">
							<span className="ui-character-stats-label flex min-w-0 items-center gap-2">
								{line.actionId ? <SourceLabel actionId={line.actionId} label={line.label} /> : line.label}
							</span>
							<span className="ui-character-stats-value ml-auto shrink-0 text-right">
								{line.values.map(value => (
									<span key={value} className="block whitespace-nowrap">
										{value}
									</span>
								))}
							</span>
						</span>
					</TableCell>
				</TableRow>
			))}
		</tbody>
	);
};

export const VersusBonusesView = (props: VersusBonusesViewProps) => {
	const [showInactive, setShowInactive] = useState(false);
	// The inactive groups as they were at a click, so the pill and its tooltip stay under the pointer until it leaves.
	const [heldInactive, setHeldInactive] = useState<ReadonlyArray<string>>();
	const groups = versusGroups(props);
	const isInactive = (group: VersusGroup) => (heldInactive ? heldInactive.includes(group.key) : group.match.state === 'off');
	const inactive = groups.filter(isInactive);
	const toggle: GroupRowsProps['onToggle'] = ({ condition, match: { state } }, byPointer) => {
		if (byPointer) setHeldInactive(inactive.map(({ key }) => key));
		// A cleared group moves to the inactive ones, which open so its pill stays in view.
		if (state === 'on') setShowInactive(true);
		props.onToggle(condition, state);
	};
	const rows = (group: VersusGroup) => <GroupRows key={group.key} group={group} onToggle={toggle} />;

	return (
		<Table variant="plain" flush onMouseLeave={() => setHeldInactive(undefined)}>
			{/* One keyed list, so a pill keeps the focus when its group moves between the halves. */}
			{[
				...groups.filter(group => !isInactive(group)).map(rows),
				inactive.length > 0 && (
					<tbody key="inactive">
						<TableRow className="ui-character-stats-row">
							<TableCell colSpan={2} className="ui-character-stats-label">
								<Button
									variant="unstyled"
									className="flex w-full cursor-pointer items-center justify-between gap-1 text-muted hover:text-link-hover focus-visible:focus-ring"
									aria-expanded={showInactive}
									onClick={() => setShowInactive(!showInactive)}>
									{i18n.t('sidebar.character_stats.versus.inactive', { count: inactive.length })}
									<Icon name="chevron-down" fixedWidth className={clsx('transition-transform duration-150', !showInactive && '-rotate-90')} />
								</Button>
							</TableCell>
						</TableRow>
					</tbody>
				),
				...(showInactive ? inactive.map(rows) : []),
			]}
		</Table>
	);
};

export const VersusBonuses = () => {
	const sim = useSim();
	const targets = useStore(sim.store, state => state.encounter.targets);
	const areaTypes = useStore(
		sim.store,
		useShallow(state => encounterAreaTypes(state.encounter)),
	);
	const zoneId = useStore(sim.store, state => state.encounter.zoneId);
	const bonuses = usePlayerStore('currentStats');
	const consumes = usePlayerStore('consumables');
	const consumables = useMemo(() => zoneConsumables(consumes, sim.db), [consumes, sim.db]);
	const toggle = useToggleCondition();
	if (!bonuses.mobTypeBonuses.length && !bonuses.areaStats.length && !bonuses.versusEffects.length && !consumables.length) return null;

	const zones = {
		consumables,
		zoneId,
		zoneOf: (zone: number) => {
			const found = sim.db.getZone(zone);
			return { name: found?.name ?? String(zone), parentZoneId: found?.parentZoneId ?? 0 };
		},
	};
	return (
		<AccordionItem value="versus" title={i18n.t('sidebar.character_stats.versus.title')} panelClassName="pb-1" testId="character-stats-group-versus">
			<VersusBonusesView bonuses={bonuses} targets={targets} areaTypes={areaTypes} zones={zones} onToggle={toggle} />
		</AccordionItem>
	);
};
