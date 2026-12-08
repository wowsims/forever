import i18n from '@i18n/config';
import { usePlayer, useSim } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useUiStore } from '@sim/hooks/useUiStore';
import { Stats } from '@sim/proto/stats';
import { SPELL_TOOLTIP_ID, SPELL_TOOLTIP_SELECTOR, tooltipPlayer } from '@sim/proto/tooltips';
import { classTalentsConfig } from '@sim/talents/factory';
import { parseTalentsString } from '@sim/talents/talents_string';
import { Switch } from '@ui-kit/Switch';
import { Tooltip } from '@ui-kit/Tooltip';
import { useMemo } from 'react';
import { useStore } from 'zustand';

import { type AnchorTarget, anchorTarget, AnchorTooltip, type TooltipSurroundings } from '../AnchorTooltip/AnchorTooltip';

/** The one tooltip every spell, item and enchant anchor opens (spellTooltipAnchor, itemTooltipAnchor, enchantTooltipAnchor), with the player's stats, talents and gear worked in. */
export const SpellTooltipHost = () => (
	<Tooltip
		id={SPELL_TOOLTIP_ID}
		anchorSelect={SPELL_TOOLTIP_SELECTOR}
		// Beside its anchor, so it covers less of a column of icons: on the right, or on the left where there is no room.
		place="right"
		maxWidth="max-w-96"
		carriesLink
		render={({ activeAnchor }) => {
			const target = anchorTarget(activeAnchor);
			return target ? <PlayerAnchorTooltip target={target} /> : null;
		}}
	/>
);

/**
 * What a tooltip's numbers read off the player: the sim's final stats, done multipliers and starting form, the class, the
 * gear and the points in each talent. With static tooltips on, the base values: no stats, multipliers or talents, but
 * the class, form and weapons still, so a weapon's damage and a form's text still read. Beside them the worn items, the
 * encounter's targets and areas, and the switch between the two.
 */
const usePlayerSurroundings = (): TooltipSurroundings => {
	const sim = useSim();
	const player = usePlayer();
	const currentStats = usePlayerStore('currentStats');
	const gear = usePlayerStore('gear');
	const talentsString = usePlayerStore('talentsString');
	const staticTooltips = useUiStore('staticTooltips');
	const targets = useStore(sim.store, state => state.encounter.targets);
	const areaTypes = useStore(sim.store, state => state.encounter.areaTypes);

	const talents = useMemo(() => {
		const config = classTalentsConfig[player.getClass()];
		const points = parseTalentsString(config, talentsString);
		return new Map(
			config.flatMap((tree, treeIdx) =>
				tree.talents.map((talent, talentIdx) => [talent.spellId, { points: points[treeIdx][talentIdx], tree: tree.name }] as const),
			),
		);
	}, [player, talentsString]);

	const reader = useMemo(() => {
		const playerClass = player.getClass();
		const form = currentStats.shapeshiftForm;
		if (staticTooltips) return tooltipPlayer(undefined, gear, new Map(), { playerClass, form });
		const talentPoints = new Map([...talents].map(([spellId, talent]) => [spellId, talent.points]));
		const stats = currentStats.finalStats ? Stats.fromProto(currentStats.finalStats) : undefined;
		return tooltipPlayer(stats, gear, talentPoints, { done: currentStats.doneMultipliers, playerClass, form });
	}, [currentStats, gear, talents, player, staticTooltips]);

	const worn = useMemo(() => new Set(gear.asArray().flatMap(piece => (piece ? [piece.id] : []))), [gear]);

	return {
		reader,
		talents,
		// The classes an item allows grey out against the player's class only with the player's values.
		playerClass: staticTooltips ? undefined : player.getClass(),
		worn,
		encounter: { targets, areaTypes },
		action: <ModeSwitch />,
	};
};

const PlayerAnchorTooltip = ({ target }: { target: AnchorTarget }) => <AnchorTooltip target={target} surroundings={usePlayerSurroundings()} />;

/** Switches every tooltip between the player's values and the game files' base ones, for every spec, in this browser. */
const ModeSwitch = () => {
	const sim = useSim();
	const staticTooltips = useUiStore('staticTooltips');
	return (
		<Switch
			value={!staticTooltips}
			onChange={dynamic => sim.setStaticTooltips(!dynamic)}
			label={i18n.t(staticTooltips ? 'mode.static' : 'mode.dynamic', { ns: 'tooltips' })}
			aria-label={i18n.t('mode.switch', { ns: 'tooltips' })}
			labelPlacement="start"
			size="xs"
			tone="neutral"
			className="mt-px shrink-0"
			testId="tooltip-mode-switch"
		/>
	);
};
