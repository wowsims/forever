import { UIDatabase } from '@generated/proto/ui';

import { getLang } from './locale_service';

// The game files' names in one locale, written by tools/locales/gen_db_names.py. An enchant is keyed
// effectId:itemId:spellId, as it has no id of its own. A name the file lacks stays English.
type DbNames = Record<'items' | 'spells' | 'enchants' | 'randomSuffixes' | 'zones' | 'factions' | 'enchantDescriptions', Record<string, string>>;

let namesPromise: Promise<DbNames | null> | null = null;

function loadDbNames(): Promise<DbNames | null> {
	const lang = getLang();
	if (lang === 'en') return Promise.resolve(null);
	namesPromise ??= fetch(`/forever/assets/database/locales/${lang}.json`)
		.then(response => (response.ok ? (response.json() as Promise<DbNames>) : null))
		.catch(error => {
			console.warn(`Database names for ${lang} failed to load:`, error);
			return null;
		});
	return namesPromise;
}

// Renames the database's entries in place into the page's language.
export async function localizeDatabase(db: UIDatabase): Promise<UIDatabase> {
	const names = await loadDbNames();
	if (!names) return db;
	const rename = (rows: Array<{ id: number; name: string }>, table: Record<string, string>) => rows.forEach(row => (row.name = table[row.id] ?? row.name));
	rename(db.items, names.items);
	rename(db.itemIcons, names.items);
	rename(db.consumables, names.items);
	rename(db.spellIcons, names.spells);
	rename(db.randomSuffixes, names.randomSuffixes);
	rename(db.zones, names.zones);
	rename(db.factions, names.factions);
	db.enchants.forEach(enchant => {
		enchant.name = names.enchants[`${enchant.effectId}:${enchant.itemId}:${enchant.spellId}`] ?? enchant.name;
	});
	return db;
}

// Renames enchant descriptions, keyed by effect id, in place into the page's language.
export async function localizeEnchantDescriptions(descriptions: Record<number, string>): Promise<Record<number, string>> {
	const names = await loadDbNames();
	if (!names) return descriptions;
	const amounts = (text: string) => (text.match(/\d+/g) ?? []).sort().join();
	for (const id in descriptions) {
		const localized = names.enchantDescriptions[id];
		// A description whose amounts changed after gen_db_names.py last ran stays English.
		if (localized && amounts(localized) === amounts(descriptions[id])) descriptions[id] = localized;
	}
	return descriptions;
}

const WOWHEAD_ITEM = 3;
const WOWHEAD_SPELL = 6;
// The tooltip's first bold run is the entity's name.
const TOOLTIP_NAME = /(<b[^>]*>)[^<]*(<\/b>)/;

type WowheadTooltipData = { name?: string; tooltip?: string };
type WowheadTooltips = { register: (type: number, fullId: string | number, dataEnv: number, locale: number, data: WowheadTooltipData) => void };

const escapeHtml = (text: string) => text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

// Wowhead's localized tooltips keep the English name of an item or spell its own locale data lacks, Forever's new
// ones most of all, while the rest of the tooltip is translated. This puts the game files' name in before the tooltip
// stores the data. tooltips.js is a deferred script after the page's module, so this waits for the page to load.
export function localizeWowheadTooltips(): void {
	if (document.readyState !== 'complete') {
		window.addEventListener('load', localizeWowheadTooltips, { once: true });
		return;
	}
	const tooltips = (window as unknown as { WH?: { Tooltips?: WowheadTooltips } }).WH?.Tooltips;
	if (!tooltips) return;
	loadDbNames().then(names => {
		if (!names) return;
		const register = tooltips.register;
		tooltips.register = function (type, fullId, dataEnv, locale, data) {
			const table = type === WOWHEAD_ITEM ? names.items : type === WOWHEAD_SPELL ? names.spells : undefined;
			const name = table?.[parseInt(String(fullId))];
			if (name && data) {
				data.name = name;
				data.tooltip = data.tooltip?.replace(TOOLTIP_NAME, `$1${escapeHtml(name)}$2`);
			}
			return register.call(this, type, fullId, dataEnv, locale, data);
		};
	});
}
