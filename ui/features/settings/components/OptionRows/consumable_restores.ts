import type { Consumable } from '@generated/proto/db';
import i18n from '@i18n/config';
import { loadedSpellTooltip, type TooltipSegment } from '@sim/proto/tooltips';

const RESOURCES = ['health', 'mana', 'rage', 'energy'] as const;
type Resource = (typeof RESOURCES)[number];

// The game files' words for each resource in a restoring spell's text.
const RESOURCE_WORDS: Record<string, Resource> = { health: 'health', life: 'health', mana: 'mana', rage: 'rage', energy: 'energy' };

// A description as plain text, its numbers at their base points, or undefined where a number depends on the player or a
// branch, which a list cannot settle.
const plainText = (segments: ReadonlyArray<TooltipSegment> | undefined): string | undefined => {
	let text = '';
	for (const segment of segments ?? []) {
		if (typeof segment === 'string') {
			text += segment;
			continue;
		}
		if (!('p' in segment)) return undefined;
		const value = segment.n;
		if (typeof value === 'number') text += value;
		else if (typeof value === 'object' && 'fx' in value && typeof value.fx.b === 'number') text += value.fx.b;
		else return undefined;
	}
	return text;
};

/** A resource a consumable restores or costs, as its on-use spell's text states it. */
export interface Restore {
	resource: Resource;
	min: number;
	max: number;
	/** A share of the resource, such as a Restored Healing Potion's 30% of health. */
	percent: boolean;
	/** What the use costs, such as a Demonic Rune's health. */
	cost: boolean;
}

// "Restores 1350 to 2250 mana", "restores 1800 life", "at the cost of 600 to 1000 life", "Increases Rage by 20 to 40",
// "Restores 30% health", and "1440 to 1760 mana and health", one amount of two resources.
const AMOUNT = /(cost of )?(?:(rage|energy) by )?(\d+)(?: to (\d+))?(%)?(?: (health|life|mana|rage|energy)(?: and (health|life|mana)\b)?)?/gi;

// Each resource one sentence names, in its order, an amount of 0 left out.
const restoresInSentence = (text: string): Array<Restore> =>
	[...text.matchAll(AMOUNT)].flatMap(([, cost, before, min, max, percent, after, also]) =>
		[before ?? after, also].flatMap(word => {
			const resource = word ? RESOURCE_WORDS[word.toLowerCase()] : undefined;
			return resource && Number(max ?? min) > 0 ? [{ resource, min: Number(min), max: Number(max ?? min), percent: !!percent, cost: !!cost }] : [];
		}),
	);

// A sentence that restores at once: "Restores …", "Instantly restores …", "Increases Rage by …". One that restores over
// time while eating, every 5 sec, or steals from an enemy names no amount a use gives.
const INSTANT = /^(?:instantly )?restores |^increases (?:rage|energy) by /i;
const OVER_TIME = /\b(?:over|every)\b/i;

/** What the text states each resource restored or spent at once, in its order. */
export const restoresIn = (text: string): Array<Restore> =>
	text
		.split(/(?<=\.)\s+/)
		.filter(sentence => INSTANT.test(sentence) && !OVER_TIME.test(sentence))
		.flatMap(sentence => restoresInSentence(sentence));

/**
 * What the consumable's on-use spells restore, such as a healthstone's health or a mana gem's mana, read off the spell
 * tooltips once they have loaded: the database carries the kind of each effect and not its amount.
 */
export const consumableRestores = (consumable: Consumable): Array<Restore> =>
	consumable.itemEffects.flatMap(effect => {
		const text = effect.buffId ? plainText(loadedSpellTooltip(effect.buffId)?.d) : undefined;
		return text ? restoresIn(text) : [];
	});

/** A restore as a list reads it: "+1800 Health", "+1350–2250 Mana", "+30% Health", or a cost as "−600–1000 Health". */
export const restoreText = ({ resource, min, max, percent, cost }: Restore): string =>
	i18n.t(cost ? 'settings_tab.rows.restore_cost' : 'settings_tab.rows.restore', {
		amount: `${min === max ? min : `${min}–${max}`}${percent ? '%' : ''}`,
		resource: i18n.t(`settings_tab.rows.resources.${resource}`),
	});
