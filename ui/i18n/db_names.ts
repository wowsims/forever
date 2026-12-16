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
