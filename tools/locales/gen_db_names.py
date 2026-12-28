"""Writes assets/database/locales/<locale>.json: the game files' names for every item, spell, enchant,
random suffix, zone and faction in db.json and leftover_db.json, in one locale. NPC names are not in the
game files' tables, so NPCs keep their English names.

The tables come as CSV from wago.tools, for one build:

    python3 tools/locales/gen_db_names.py <build> <locale> [<classic era build>]
    # e.g. 1.60.1.71427 koKR 1.15.9.71313 [--dbcache <game>/Cache/ADB/koKR/DBCache.bin]

The Forever build's ItemSparse leaves out about half the database's items, which reach the game through hotfixes.
The game sends an install the hotfixed rows in its own text language and caches them in DBCache.bin, and the one
public copy of that file, raidbots', is enUS. So tools/locales/hotfixes/<locale>.json keeps the item and spell names
a game install in the locale got by hotfix, where they differ from the build's, and the script reads it on every run. With
--dbcache, the script first writes that file again from a DBCache.bin of the build, found at
Cache/ADB/<locale>/DBCache.bin in a game install with the text language set to the locale. A hotfix name stands over
the build's when the file is of the same build, and otherwise only names what the build leaves unnamed.
Items still unnamed take their name from the Classic Era build's ItemSparse, but only where its English name is the database's, case aside: Forever renamed some items.
Items still unnamed after that take their name from Wowhead's tooltip in the locale. Wowhead
writes a name it has not translated in brackets, and those are left out. It also answers some items with another
locale's name, so for koKR a Wowhead name is kept only when it has Hangul in it.

An enchant has no id of its own in the database, so its name is keyed effectId:itemId:spellId. It takes the
locale's name from the same table its English name came from: the item, its own spell, the enchanting spell of
the same English name, or SpellItemEnchantment.
Forever's new enchanting scrolls have an English name in the koKR ItemSparse, so for koKR an item name without
Hangul gives way to the spell's.
"""

import argparse
import concurrent.futures
import csv
import io
import json
import re
import struct
import sys
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DB_FILES = [ROOT / 'assets/database/db.json', ROOT / 'assets/database/leftover_db.json']
ITEM_BONUS_SUFFIX = 5
HOTFIX_DIR = ROOT / 'tools/locales/hotfixes'

# The name's place among the strings a hotfix row starts with. The row leaves out the id and holds the table's
# fields in WoWDBDefs order: ItemSparse's are Description, Display3, Display2, Display1, Display.
HOTFIX_NAME_STRING = {'ItemSparse': 4, 'SpellName': 0}
# The hash Blizzard's SStrHash gives a table's upper-cased name, as tools/db2tool/wdc/hotfix.go computes it.
SSTRHASH_TABLE = [
	0x486E26EE, 0xDCAA16B3, 0xE1918EEF, 0x202DAFDB, 0x341C7DC7, 0x1C365303, 0x40EF2D37, 0x65FD5E49,
	0xD6057177, 0x904ECE93, 0x1C38024F, 0x98FD323B, 0xE3061AE7, 0xA39B0FA1, 0x9797F25F, 0xE4444563,
]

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


def table_hash(table):
	v, x = 0x7FED7FED, 0xEEEEEEEE
	for c in table.upper().encode():
		v = (v + x) & 0xFFFFFFFF
		v ^= (SSTRHASH_TABLE[c >> 4] - SSTRHASH_TABLE[c & 0xF]) & 0xFFFFFFFF
		x = (x * 33 + v + c + 3) & 0xFFFFFFFF
	return v


def read_dbcache(path):
	"""The build a DBCache.bin is of, and the names its rows give each table in HOTFIX_NAME_STRING, {table: {id: name}}.
	Rows apply as db2tool applies them: in push order, a row cached on demand dropped when a server push of the row
	comes after it, and a record without data deleting the row. Push ids from 0x01000000 up are the ones given to rows
	cached on demand."""
	data = Path(path).read_bytes()
	magic, version, build = struct.unpack_from('<4sII', data)
	if magic != b'XFTH' or version != 9:
		sys.exit(f'{path} is not an XFTH v9 DBCache.bin')
	tables = {table_hash(table): table for table in HOTFIX_NAME_STRING}
	records, pos = [], 44
	while pos < len(data):
		if data[pos:pos + 4] != b'XFTH':
			sys.exit(f'{path} is corrupted at offset {pos}')
		# Entry: magic, region, push, unique id, table hash, record id, data size, status and 3 bytes of padding.
		push, table, record_id, size = struct.unpack_from('<i4xIiI', data, pos + 8)
		valid = data[pos + 28] == 1
		if (table := tables.get(table)) is not None:
			records.append((push, table, record_id, data[pos + 32:pos + 32 + size] if valid and size else None))
		pos += 32 + size
	synthetic = lambda push: push >= 0x01000000
	last_push = {(table, record_id): i for i, (push, table, record_id, _) in enumerate(records) if 0 < push < 0x01000000}
	records = [r for i, r in enumerate(records) if not (synthetic(r[0]) and i < last_push.get((r[1], r[2]), -1))]
	out = {table: {} for table in HOTFIX_NAME_STRING}
	for _, table, record_id, row in sorted(records, key=lambda r: r[0]):
		if row is None:
			out[table].pop(record_id, None)
		else:
			out[table][record_id] = row.split(b'\0')[HOTFIX_NAME_STRING[table]].decode('utf-8')
	return build, out


def hotfix_names(build, locale, dbcache, items, spells):
	"""The hotfix names for the locale, written first from dbcache if given, and whether they are of build."""
	path = HOTFIX_DIR / f'{locale}.json'
	if dbcache:
		cache_build, cached = read_dbcache(dbcache)
		if str(cache_build) != build.split('.')[-1]:
			sys.exit(f'{dbcache} is of build {cache_build}, not {build}')
		hotfixes = {
			'build': build,
			'items': {str(i): name for i, name in sorted(cached['ItemSparse'].items()) if name and items.get(i) != name},
			'spells': {str(i): name for i, name in sorted(cached['SpellName'].items()) if name and spells.get(i) != name},
		}
		path.parent.mkdir(exist_ok=True)
		path.write_text(json.dumps(hotfixes, ensure_ascii=False, indent='\t') + '\n', encoding='utf-8', newline='\n')
		print(f'wrote {path.relative_to(ROOT)}: {len(hotfixes["items"])} items, {len(hotfixes["spells"])} spells')
	elif path.exists():
		hotfixes = json.loads(path.read_text(encoding='utf-8'))
	else:
		return {'items': {}, 'spells': {}}, False
	return hotfixes, hotfixes['build'] == build


def names(rows, column):
	return {int(row['ID']): row[column] for row in rows if row[column]}


def main(build, locale, era_build=None, dbcache=None):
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
	hotfixes, same_build = hotfix_names(build, locale, dbcache, items, spells)
	for table, key in ((items, 'items'), (spells, 'spells')):
		for i, name in hotfixes[key].items():
			if same_build or int(i) not in table:
				table[int(i)] = name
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
	parser = argparse.ArgumentParser(description=__doc__.split('\n\n')[0])
	parser.add_argument('build')
	parser.add_argument('locale')
	parser.add_argument('era_build', nargs='?')
	parser.add_argument('--dbcache', help="a DBCache.bin of the build from a game install in the locale, to write tools/locales/hotfixes/<locale>.json again")
	args = parser.parse_args()
	main(args.build, args.locale, args.era_build, args.dbcache)
