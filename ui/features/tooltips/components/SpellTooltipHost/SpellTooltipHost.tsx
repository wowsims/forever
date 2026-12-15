import { usePlayer, useSim } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { useUiStore } from '@sim/hooks/useUiStore';
import { Stats } from '@sim/proto/stats';
import { SPELL_TOOLTIP_ID, SPELL_TOOLTIP_SELECTOR, tooltipPlayer } from '@sim/proto/tooltips';
import { classTalentsConfig } from '@sim/talents/factory';
import { parseTalentsString } from '@sim/talents/talents_string';
import { Tooltip } from '@ui-kit/Tooltip';
import { useEffect, useMemo } from 'react';
import { useStore } from 'zustand';

import { holdsNewTabKey } from '../../../../shared/pointer';
import { anchorPageUrl, type AnchorTarget, anchorTarget, AnchorTooltip, type TooltipSurroundings } from '../AnchorTooltip/AnchorTooltip';

/**
 * The one tooltip every spell, item and enchant anchor opens (spellTooltipAnchor, itemTooltipAnchor, enchantTooltipAnchor), with the player's stats, talents and gear worked in.
 * A click on any of them with Ctrl, or ⌘ on Apple's systems, opens its page in a new tab.
 */
export const SpellTooltipHost = () => {
	useNewTabClick();
	return (
		<Tooltip
			id={SPELL_TOOLTIP_ID}
			anchorSelect={SPELL_TOOLTIP_SELECTOR}
			place="beside"
			maxWidth="max-w-none"
			carriesLink
			render={({ activeAnchor }) => {
				const target = anchorTarget(activeAnchor);
				return target ? <PlayerAnchorTooltip target={target} /> : null;
			}}
		/>
	);
};

const useNewTabClick = () =>
	useEffect(() => {
		const openPage = (event: MouseEvent) => {
			if (!holdsNewTabKey(event) || !(event.target instanceof Element)) return;
			const anchor = event.target.closest(SPELL_TOOLTIP_SELECTOR);
			const target = anchorTarget(anchor);
			const pageUrl = target && anchorPageUrl(target);
			if (!pageUrl) return;
			// The anchor's own click, such as a talent's point or a slot's picker, does not run.
			event.stopPropagation();
			// A link to the page opens it the browser's own way, in a tab behind this one.
			if (anchor instanceof HTMLAnchorElement && anchor.href === pageUrl) return;
			event.preventDefault();
			window.open(pageUrl, '_blank', 'noopener,noreferrer');
		};
		document.addEventListener('click', openPage, true);
		return () => document.removeEventListener('click', openPage, true);
	}, []);

/**
 * What a tooltip's numbers read off the player: the sim's final stats, done multipliers and starting form, the class, the
 * gear and the points in each talent. With static tooltips on, the base values: no stats, multipliers or talents, but
 * the class, form and weapons still, so a weapon's damage and a form's text still read. Beside them the worn items and the
 * encounter's targets and areas.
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
	};
};

const PlayerAnchorTooltip = ({ target }: { target: AnchorTarget }) => <AnchorTooltip target={target} surroundings={usePlayerSurroundings()} />;
