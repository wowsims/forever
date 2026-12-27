import type {
	AddWave,
	EncounterPlan,
	PlanBossAbility,
	PlanDamageAmp,
	PlanDowntime,
	PlanEnemyMove,
	PlanMove,
	PlanTankSwap,
	Target,
} from '@generated/proto/common';
import { PlanBossAbility_Kind } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateMobType, translateSpellSchool } from '@i18n/localization';

import type { PlanEventRef } from '../../../model/lanes';
import {
	eventLabelKey,
	eventWindow,
	firesAtInstants,
	getEvent,
	healthSegments,
	isAreaAbility,
	isBossCastArea,
	moveSeconds,
	repeatOf,
	walkInSeconds,
} from '../../../model/lanes';
import type { TimeWindow } from '../../../model/time';
import { fractionToSeconds } from '../../../model/time';
import { ABILITY_KINDS, AMP_TYPES, ENEMY_SIDES, plannerText, type PlanSection } from './configs';

// A health percent as read, to a tenth: a hold across a downtime can start at a third of the way down a line.
export const formatPercent = (percent: number): number => Number(percent.toFixed(1));

export const formatSeconds = (seconds: number): string => plannerText('seconds', { value: Number(seconds.toFixed(1)) });

export const eventName = (plan: EncounterPlan, ref: PlanEventRef): string => {
	const named = getEvent(plan, ref)?.name;
	return named || plannerText('event_name', { event: i18n.t(eventLabelKey(ref.kind)), number: ref.index + 1 });
};

// Who an enemy move sends where. With no distance an add goes to the boss, the first target, and the boss back to where it
// started.
export const enemyMoveParts = (plan: EncounterPlan, move: PlanEnemyMove, targetNames: ReadonlyArray<string>): { place: string; name: string } => ({
	place:
		move.yards > 0
			? plannerText('enemy_move_to', { yards: move.yards })
			: plannerText(!move.wave && move.index === 0 ? 'enemy_move_back' : 'enemy_move_to_boss'),
	name: move.wave
		? eventName(plan, { kind: 'wave', index: move.index })
		: (targetNames[move.index] ?? plannerText('target_name', { number: move.index + 1 })),
});

// "20 yd: Boss".
const enemyMoveText = (...args: Parameters<typeof enemyMoveParts>): string => plannerText('enemy_move_label', enemyMoveParts(...args));

// The first occurrence keeps the bare name. The repeats after it count from 2.
export const occurrenceName = (name: string, occurrence: number): string =>
	occurrence > 1 ? plannerText('occurrence_name', { name, number: occurrence }) : name;

// Reads the times from `window` when one is given, so a bar can describe where a drag has it.
export const eventValueText = (
	plan: EncounterPlan,
	ref: PlanEventRef,
	baseSeconds: number,
	targetNames: ReadonlyArray<string>,
	window?: TimeWindow,
): string => {
	const way = ref.kind === 'enemyMove' && plan.enemyMoves[ref.index] && enemyMoveText(plan, plan.enemyMoves[ref.index], targetNames);
	const name = [eventName(plan, ref), way].filter(Boolean).join(', ');
	const stored = eventWindow(plan, ref);
	if (!stored) return name;
	if (ref.kind === 'bossHealth') {
		const segment = healthSegments(plan).find(found => found.index === ref.index);
		const start = formatSeconds(fractionToSeconds(window?.start ?? segment?.start ?? 0, baseSeconds));
		const end = formatSeconds(fractionToSeconds(window?.end ?? segment?.end ?? 0, baseSeconds));
		return plannerText('health_value', {
			name,
			from: formatPercent(segment?.fromPercent ?? 100),
			to: formatPercent(segment?.toPercent ?? 100),
			start,
			end,
		});
	}
	const shown = window ?? ('at' in stored ? { start: stored.at, end: stored.at } : stored);
	const at = formatSeconds(fractionToSeconds(shown.start, baseSeconds));
	const walks = ref.kind === 'move' || (ref.kind === 'enemyMove' && plan.enemyMoves[ref.index].seconds > 0);
	if (!('at' in stored) || (walks && window))
		return plannerText('span_value', { name, start: at, end: formatSeconds(fractionToSeconds(shown.end, baseSeconds)) });
	return plannerText('point_value', { name, at });
};

// A hover tooltip: the title on the first line, then one line per rule.
interface EventTip {
	title: string;
	lines: ReadonlyArray<string>;
}

// A tooltip anchor carries its text in one attribute, a line each. `parseTip` reads it back for the Tooltip to render.
export const serializeTip = (tip: EventTip): string => [tip.title, ...tip.lines].join('\n');
export const parseTip = (text: string | null | undefined): EventTip | undefined => {
	if (!text) return undefined;
	const [title, ...lines] = text.split('\n');
	return { title, lines };
};

// "Adds #2 — Add wave 'Adds'": a repeat of an event leads its title with the occurrence.
export const occurrenceTip = (tip: EventTip, label: string): EventTip => ({ ...tip, title: plannerText('tip.occurrence_title', { label, title: tip.title }) });

// "3 adds (Lvl 60 Beast ×2, Lvl 61 Demon)": the adds grouped by level and mob type, in the order they first appear.
const addsSummary = (adds: ReadonlyArray<Target>): string => {
	const groups = new Map<string, { level: number; type: string; count: number }>();
	for (const add of adds) {
		const key = `${add.level}:${add.mobType}`;
		const group = groups.get(key) ?? { level: add.level, type: translateMobType(add.mobType), count: 0 };
		group.count++;
		groups.set(key, group);
	}
	const listed = [...groups.values()].map(group =>
		plannerText(group.count > 1 ? 'tip.add_group_count' : 'tip.add_group', { level: group.level, type: group.type, count: group.count }),
	);
	return plannerText('tip.adds', { count: adds.length, groups: listed.join(', ') });
};

const percentOf = (share: number): number => Number((share * 100).toFixed(1));

// The values of a closed section of the event panel, shown beside its title.
export const sectionSummary = (section: PlanSection, plan: EncounterPlan, ref: PlanEventRef, baseSeconds: number): string => {
	const event = getEvent(plan, ref);
	const window = eventWindow(plan, ref);
	if (!event || !window) return '';
	const summary = (key: string, options?: Record<string, string | number>) => plannerText(`panel.summary.${key}`, options);
	const tip = (key: string, options?: Record<string, string | number>) => plannerText(`tip.${key}`, options);
	const sec = (fraction: number) => formatSeconds(fractionToSeconds(fraction, baseSeconds));
	const ability = event as PlanBossAbility;
	const wave = event as AddWave;
	switch (section) {
		case 'timing':
			return 'at' in window ? sec(window.at) : tip('range', { start: sec(window.start), end: sec(window.end) });
		case 'repeat': {
			const repeat = 'repeat' in event ? event.repeat : undefined;
			if (!repeat || repeat.interval <= 0) return summary('none');
			const interval = sec(repeat.interval);
			return repeat.count > 0 ? summary('repeat_count', { interval, count: repeat.count }) : summary('repeat', { interval });
		}
		case 'damage':
			return ability.kind === PlanBossAbility_Kind.Strike
				? tip('weapon', { percent: ability.weaponPercent })
				: tip('school_damage', { school: translateSpellSchool(ability.school), min: ability.minDamage, max: ability.maxDamage });
		case 'effect':
			if (ref.kind === 'amp') return summary('percent', { percent: (event as PlanDamageAmp).percent });
			if (isAreaAbility(ability)) return ability.fearDuration > 0 ? tip('fears', { time: formatSeconds(ability.fearDuration) }) : summary('none');
			return ability.kind === PlanBossAbility_Kind.Thrash
				? tip('proc', { chance: ability.procChance })
				: tip('swing_speed', { value: ability.swingSpeedMultiplier });
		case 'execute':
			return summary('execute', {
				below20: percentOf(wave.executeProportion20),
				below35: percentOf(wave.executeProportion35),
				kill: percentOf(wave.killShare),
			});
		case 'debuffs':
			return wave.holdDebuffs ? summary('debuffs_off') : summary('debuffs_on', { delay: formatSeconds(wave.debuffDelay) });
		case 'adds':
			return summary('adds', { count: wave.adds.length });
	}
};

export const eventTooltip = (
	plan: EncounterPlan,
	ref: PlanEventRef,
	baseSeconds: number,
	targetNames: ReadonlyArray<string>,
	window?: TimeWindow,
): EventTip => {
	const event = getEvent(plan, ref);
	if (!event) return { title: '', lines: [] };
	const tip = (key: string, options?: Record<string, string | number>) => plannerText(`tip.${key}`, options);
	const sec = (fraction: number) => formatSeconds(fractionToSeconds(fraction, baseSeconds));
	const found = eventWindow(plan, ref);
	const stored = !found ? { start: 0, end: 0 } : 'at' in found ? { start: found.at, end: found.at } : found;
	const shown = window ?? stored;
	const range = tip('range', { start: sec(shown.start), end: sec(shown.end) });
	const interval = repeatOf(plan, ref)?.interval ?? 0;
	const every = interval > 0 ? [tip('every', { interval: sec(interval) })] : [];
	const built = (title: string, lines: ReadonlyArray<string | undefined>): EventTip => ({ title, lines: lines.filter((line): line is string => !!line) });
	switch (ref.kind) {
		case 'bossHealth': {
			const segment = healthSegments(plan).find(found => found.index === ref.index);
			const covered = window ?? { start: segment?.start ?? 0, end: segment?.end ?? 0 };
			const [from, to] = [segment?.fromPercent ?? 100, segment?.toPercent ?? 100];
			const curve =
				from === to ? tip('health_hold', { percent: formatPercent(from) }) : tip('health', { from: formatPercent(from), to: formatPercent(to) });
			return built(eventName(plan, ref), [curve, tip('range', { start: sec(covered.start), end: sec(covered.end) })]);
		}
		case 'downtime': {
			const downtime = event as PlanDowntime;
			const target = targetNames[downtime.targetIndex] ?? plannerText('target_name', { number: downtime.targetIndex + 1 });
			return built(tip('downtime'), [target, range, downtime.clearDebuffs ? tip('clears_debuffs') : undefined]);
		}
		case 'tankSwap': {
			const swap = event as PlanTankSwap;
			const target = targetNames[swap.targetIndex] ?? plannerText('target_name', { number: swap.targetIndex + 1 });
			return built(tip('tank_swap'), [target, range, ...every, tip('tank_swap_moves'), tip('tank_swap_stays'), tip('tank_swap_tank')]);
		}
		case 'ability': {
			const ability = event as PlanBossAbility;
			const kind = plannerText(`ability_kinds.${ABILITY_KINDS.find(([value]) => value === ability.kind)?.[1]}`);
			const details: Array<string> = [];
			switch (ability.kind) {
				case PlanBossAbility_Kind.SpellHit:
					details.push(
						tip('school_damage', { school: translateSpellSchool(ability.school), min: ability.minDamage, max: ability.maxDamage }),
						tip('cast', { time: formatSeconds(ability.castTime) }),
					);
					break;
				case PlanBossAbility_Kind.Strike:
					details.push(tip('weapon', { percent: ability.weaponPercent }));
					break;
				case PlanBossAbility_Kind.Thrash:
					details.push(tip('proc', { chance: ability.procChance }));
					if (ability.extraAttacks > 0) details.push(tip('extra_attacks', { count: ability.extraAttacks }));
					if (ability.icd > 0) details.push(tip('icd', { time: formatSeconds(ability.icd) }));
					break;
				case PlanBossAbility_Kind.Pulse:
				case PlanBossAbility_Kind.AreaHit: {
					if (ability.maxDamage > 0 || ability.fearDuration <= 0)
						details.push(tip('school_damage', { school: translateSpellSchool(ability.school), min: ability.minDamage, max: ability.maxDamage }));
					const bossCast = isBossCastArea(ability);
					if (bossCast) {
						const target = targetNames[ability.targetIndex] ?? plannerText('target_name', { number: ability.targetIndex + 1 });
						details.push(tip('cast_by', { target }), tip('cast', { time: formatSeconds(ability.castTime) }));
					}
					if (ability.kind === PlanBossAbility_Kind.Pulse) {
						const interval = formatSeconds(ability.tickInterval);
						details.push(
							ability.tickJitter > 0 ? tip('ticks_jitter', { interval, jitter: formatSeconds(ability.tickJitter) }) : tip('ticks', { interval }),
						);
						// The first tick lands at the window's start, or as a boss's cast ends, so a window with less than one
						// interval left after that still ticks once, and one the cast outlasts never does.
						const ticking = (shown.end - shown.start) * baseSeconds - (bossCast ? Math.max(ability.castTime, 0) : 0);
						if (bossCast && ticking <= 0) details.push(tip('ticks_none'));
						else if (ability.tickInterval > 0 && ticking < ability.tickInterval) details.push(tip('ticks_once'));
					}
					details.push(
						ability.spareChance > 0 ? tip('hits_share', { percent: formatPercent(100 - ability.spareChance) }) : tip('hits_all'),
						tip(ability.resistible ? 'resistible' : 'environmental'),
					);
					if (ability.avoidable) details.push(tip('avoidable'));
					if (ability.fearDuration > 0) details.push(tip('fears', { time: formatSeconds(ability.fearDuration) }));
					break;
				}
				default:
					details.push(tip('swing_speed', { value: ability.swingSpeedMultiplier }));
			}
			const when = firesAtInstants(ability) ? [tip('at', { at: sec(shown.start) }), ...every] : [range, ...every];
			return built(kind, [...details, ...when]);
		}
		case 'wave': {
			const wave = event as AddWave;
			const jitter = wave.spawn?.jitter ?? 0;
			const spawn = jitter > 0 ? tip('spawns_jitter', { at: sec(shown.start), jitter: sec(jitter) }) : tip('spawns', { at: sec(shown.start) });
			return built(tip('wave', { name: eventName(plan, ref) }), [
				addsSummary(wave.adds),
				spawn,
				wave.lifetimeJitter > 0
					? tip('lives_jitter', { time: sec(shown.end - shown.start), jitter: sec(wave.lifetimeJitter) })
					: tip('lives', { time: sec(shown.end - shown.start) }),
				wave.standsAt > 0 ? tip(`stands_${ENEMY_SIDES.find(([value]) => value === wave.side)?.[1]}`, { yards: wave.standsAt }) : undefined,
				wave.walkInYards > 0 ? tip('walks_in', { yards: wave.walkInYards, time: formatSeconds(walkInSeconds(wave)) }) : undefined,
				wave.attackFirst ? tip('attacked_first') : undefined,
				...every,
				tip('kill_share', { percent: Number((wave.killShare * 100).toFixed(1)) }),
			]);
		}
		case 'move': {
			const move = event as PlanMove;
			const time = formatSeconds(Number(moveSeconds(move).toFixed(2)));
			return built(tip('move'), [
				tip('at', { at: sec(shown.start) }),
				tip('move_yards', { yards: move.yards, time }),
				move.seconds > 0 ? tip('move_stays', { time: formatSeconds(move.seconds) }) : undefined,
				...every,
			]);
		}
		case 'enemyMove': {
			const move = event as PlanEnemyMove;
			return built(tip('enemy_move'), [
				enemyMoveText(plan, move, targetNames),
				tip('at', { at: sec(shown.start) }),
				move.seconds > 0 ? tip('takes', { time: formatSeconds(move.seconds) }) : tip('run_speed'),
				...every,
			]);
		}
		default: {
			const amp = event as PlanDamageAmp;
			const type = plannerText(`amp_types.${AMP_TYPES.find(([value]) => value === amp.type)?.[1]}`);
			return built(tip('amp'), [tip('amp_value', { type, percent: amp.percent }), range, ...every]);
		}
	}
};
