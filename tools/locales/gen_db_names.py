"""Writes assets/database/locales/<locale>.json: the game files' names for every item, spell, enchant,
random suffix, zone and faction in db.json and leftover_db.json, in one locale. NPC names are not in the
game files' tables, so NPCs keep their English names.

The tables come as CSV from wago.tools, for one build:

    python3 tools/locales/gen_db_names.py <build> <locale> [<classic era build>]
    # e.g. 1.60.1.71309 koKR 1.15.9.71313

The Forever build's ItemSparse leaves out about half the database's items, which reach the game through hotfixes.
Those take their name from the Classic Era build's ItemSparse, but only where its English name is the database's, case aside: Forever renamed some items.
Items still unnamed after that, Forever's new ones, take their name from Wowhead's tooltip in the locale. Wowhead
writes a name it has not translated in brackets, and those are left out. It also answers some items with another
locale's name, so for koKR a Wowhead name is kept only when it has Hangul in it.

An enchant has no id of its own in the database, so its name is keyed effectId:itemId:spellId. It takes the
locale's name from the same table its English name came from: the item, its own spell, the enchanting spell of
the same English name, or SpellItemEnchantment.
Forever's new enchanting scrolls have an English name in the koKR ItemSparse, so for koKR an item name without
Hangul gives way to the spell's.
"""

import concurrent.futures
import csv
import io
import json
import re
import sys
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DB_FILES = [ROOT / 'assets/database/db.json', ROOT / 'assets/database/leftover_db.json']
ITEM_BONUS_SUFFIX = 5

csv.field_size_limit(sys.maxsize)

# Letters a name in the locale must have. Only koKR has an entry, so another locale keeps every name.
LOCALE_LETTERS = {'koKR': re.compile('[\uac00-\ud7a3]')}


def localized(name, locale):
	letters = LOCALE_LETTERS.get(locale)
	return name if name and (letters is None or letters.search(name)) else None


def fetch(table, build, locale=None):
	url = f'https://wago.tools/db2/{table}/csv?build={build}'
	if locale:
		url += f'&locale={locale}'
	request = urllib.request.Request(url, headers={'User-Agent': 'wowsims-locales'})
	with urllib.request.urlopen(request, timeout=300) as response:
		return list(csv.DictReader(io.StringIO(response.read().decode('utf-8'))))


def wowhead_name(item_id, locale):
	url = f'https://nether.wowhead.com/forever/{locale[:2]}/tooltip/item/{item_id}?dataEnv=16'
	request = urllib.request.Request(url, headers={'User-Agent': 'Mozilla/5.0'})
	try:
		with urllib.request.urlopen(request, timeout=30) as response:
			name = json.load(response).get('name', '')
	except Exception:
		return None
	return None if not name or name.startswith('[') else localized(name, locale)


def names(rows, column):
	return {int(row['ID']): row[column] for row in rows if row[column]}


def main(build, locale, era_build=None):
	items = names(fetch('ItemSparse', build, locale), 'Display_lang')
	era_items = names(fetch('ItemSparse', era_build, locale), 'Display_lang') if era_build else {}
	era_items_en = names(fetch('ItemSparse', era_build, 'enUS'), 'Display_lang') if era_build else {}
	spells = names(fetch('SpellName', build, locale), 'Name_lang')
	enchantments = names(fetch('SpellItemEnchantment', build, locale), 'Name_lang')
	descriptions = names(fetch('ItemNameDescription', build, locale), 'Description_lang')
	zones = names(fetch('AreaTable', build, locale), 'AreaName_lang')
	factions = names(fetch('Faction', build, locale), 'Name_lang')
	items_en = names(fetch('ItemSparse', build, 'enUS'), 'Display_lang')
	spells_en = names(fetch('SpellName', build, 'enUS'), 'Name_lang')
	suffixes = {
		int(row['ParentItemBonusListID']): descriptions[int(row['Value_0'])]
		for row in fetch('ItemBonus', build)
		if int(row['Type']) == ITEM_BONUS_SUFFIX and int(row['Value_0']) in descriptions
	}

	dbs = [json.loads(path.read_text(encoding='utf-8')) for path in DB_FILES]
	rows = lambda key: [row for db in dbs for row in db.get(key, [])]
	pick = lambda table, ids: {str(i): table[i] for i in sorted(set(ids)) if i in table}
	for row in rows('items') + rows('itemIcons') + rows('consumables'):
		if row['id'] not in items and row['id'] in era_items and era_items_en.get(row['id'], '').strip().lower() == row['name'].lower():
			items[row['id']] = era_items[row['id']]
	unnamed = sorted({row['id'] for row in rows('items') + rows('itemIcons') + rows('consumables')} - items.keys())
	with concurrent.futures.ThreadPoolExecutor(4) as pool:
		for item_id, name in zip(unnamed, pool.map(lambda i: wowhead_name(i, locale), unnamed)):
			if name:
				items[item_id] = name

	out = {
		'build': build,
		'items': pick(items, [r['id'] for key in ('items', 'itemIcons', 'consumables') for r in rows(key)]),
		'spells': pick(spells, [r['id'] for r in rows('spellIcons')]),
		'enchants': {},
		'randomSuffixes': pick(suffixes, [r['id'] for r in rows('randomSuffixes')]),
		'zones': pick(zones, [r['id'] for r in rows('zones')]),
		'factions': pick(factions, [r['id'] for r in rows('factions')]),
	}
	spell_ids_by_name = {}
	for spell_id, name in spells_en.items():
		spell_ids_by_name.setdefault(name, []).append(spell_id)
	for enchant in rows('enchants'):
		effect_id, item_id, spell_id = enchant.get('effectId', 0), enchant.get('itemId', 0), enchant.get('spellId', 0)
		from_item = item_id and items_en.get(item_id) == enchant['name']
		from_spell = spell_id and spells_en.get(spell_id) == enchant['name']
		if from_item or from_spell:
			name = (from_item and localized(items.get(item_id), locale)) or (from_spell and localized(spells.get(spell_id), locale))
		else:
			# Most enchants take their name from the enchanting spell, which is not the enchant's own spellId.
			taught = {localized(spells.get(i), locale) for i in spell_ids_by_name.get(enchant['name'], [])} - {None}
			name = taught.pop() if len(taught) == 1 else enchantments.get(effect_id)
		if name:
			out['enchants'][f'{effect_id}:{item_id}:{spell_id}'] = name

	# assets/enchants/descriptions.json holds SpellItemEnchantment's English names with their $kN amounts filled in.
	# The locale's name takes the same amounts. A description that does not match its English name stays English.
	enchantments_en = names(fetch('SpellItemEnchantment', build, 'enUS'), 'Name_lang')
	out['enchantDescriptions'] = {}
	for effect_id, description in json.loads((ROOT / 'assets/enchants/descriptions.json').read_text(encoding='utf-8')).items():
		template, name = enchantments_en.get(int(effect_id)), enchantments.get(int(effect_id))
		if not template or not name:
			continue
		spaced = lambda text: re.sub(r'\s*/\s*', ' / ', text)
		pattern = re.escape(spaced(template))
		for key in re.findall(r'\\\$k(\d)', pattern):
			pattern = pattern.replace(f'\\$k{key}', f'(?P<k{key}>\\d+)', 1)
		match = re.fullmatch(pattern, spaced(description))
		if match:
			out['enchantDescriptions'][effect_id] = re.sub(r'\$k(\d)', lambda k: match.group(f'k{k.group(1)}'), name)

	path = ROOT / f'assets/database/locales/{locale[:2]}.json'
	path.parent.mkdir(exist_ok=True)
	path.write_text(json.dumps(out, ensure_ascii=False, separators=(',', ':')) + '\n', encoding='utf-8', newline='\n')
	for key, value in out.items():
		if isinstance(value, dict):
			print(f'{key}: {len(value)}')
	print(f'wrote {path.relative_to(ROOT)}')


if __name__ == '__main__':
	main(*sys.argv[1:4])
