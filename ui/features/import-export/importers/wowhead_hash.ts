// The last part of a Wowhead gear planner link, after `/CLASS/RACE/`. Its first character, read in the alphabet
// below, is the format version. Below version 5 the rest is base64 of a byte string; from version 5 each character
// holds six bits and every number has a variable length, its leading bits giving how many characters follow.

const ALPHABET = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_';
const LEGACY_FORMAT_BELOW = 5;
const WOWHEAD_HASH_VERSION = 5;

export interface WowheadHashItem {
	slotId: number;
	itemId: number;
	// The first is the item's enchant and a later one a second enchant; 0 marks an empty place.
	enchantIds: number[];
	randomEnchantId?: number;
}

interface WowheadHash {
	version: number;
	// The game version the planner was set to; absent below version 2.
	dataEnv?: number;
	level?: number;
	// Digits per talent, the three trees split by `-`.
	talents: string;
	items: WowheadHashItem[];
}

const readNumber = (chars: number[]): number => {
	if (!chars.length) return 0;
	let extraChars = 0;
	for (let lead = chars[0]; lead & 32; lead <<= 1) extraChars++;
	let value = chars.shift()! & (63 >> (extraChars + 1));
	let offset = 0;
	for (let n = 1; n <= extraChars; n++) {
		offset += 1 << (5 * n);
		value = (value << 6) | (chars.shift() ?? 0);
	}
	return value + offset;
};

const writeNumber = (value: number): number[] => {
	let lead = 0;
	for (let length = 1; length <= 5; length++) {
		if (value < 1 << (5 * length)) {
			const chars: number[] = [];
			while (chars.length < length) {
				chars.unshift(value & 63);
				value >>= 6;
			}
			chars[0] |= lead;
			return chars;
		}
		value -= 1 << (5 * length);
		lead = (64 | lead) >> 1;
	}
	throw new Error(`${value} is too large for a Wowhead gear planner link`);
};

const readString = (chars: number[]): string =>
	chars
		.splice(0, readNumber(chars))
		.map(char => ALPHABET[char])
		.join('');

// Each tree is its talent count, then its digits seven to a number, three bits each.
const readTalents = (chars: number[]): string => {
	const trees: string[] = [];
	for (let tree = 0; tree < 3; tree++) {
		let digits = '';
		for (let count = readNumber(chars); count > 0;) {
			let group = '';
			for (let packed = readNumber(chars); count > 0 && group.length < 7; count--, packed >>= 3) {
				group = `${packed & 7}${group}`;
			}
			digits += group;
		}
		trees.push(digits);
	}
	return trees.join('-').replace(/-+$/, '');
};

const writeTalents = (talents: string): number[] => {
	const chars: number[] = [];
	const trees = talents.split('-');
	for (let tree = 0; tree < 3; tree++) {
		const digits = trees[tree] ?? '';
		chars.push(...writeNumber(digits.length));
		for (let start = 0; start < digits.length; start += 7) {
			const packed = [...digits.slice(start, start + 7)].reduce((value, digit) => (value << 3) | parseInt(digit), 0);
			chars.push(...writeNumber(packed));
		}
	}
	return chars;
};

// Each item is its flags (128 a random enchant, 64 an upgrade, 32 a reforge, then three bits of gem count and two
// of enchant count), its slot and item id, then each value its flags mark, in that order.
const readItems = (chars: number[]): WowheadHashItem[] => {
	const items: WowheadHashItem[] = [];
	for (let count = readNumber(chars); count > 0; count--) {
		const flags = readNumber(chars);
		const item: WowheadHashItem = { slotId: readNumber(chars), itemId: readNumber(chars), enchantIds: [] };
		if (flags & 128) {
			const packed = readNumber(chars);
			item.randomEnchantId = packed & 1 ? -(packed >> 1) : packed >> 1;
		}
		if (flags & 64) readNumber(chars);
		if (flags & 32) readNumber(chars);
		for (let gems = (flags >> 2) & 7; gems > 0; gems--) readNumber(chars);
		for (let enchants = flags & 3; enchants > 0; enchants--) item.enchantIds.push(readNumber(chars));
		items.push(item);
	}
	return items;
};

// After the version: data env, gender + 1, level, talents and the talent hash version, the legacy calculator's
// string, the items and the shapeshift form. The talent hash version and the legacy string are left out of the
// import: the first only prefixes the talent digits, the second holds what the gear planner shows beside them.
const readCurrent = (version: number, chars: number[]): WowheadHash => {
	const dataEnv = readNumber(chars);
	readNumber(chars);
	const level = readNumber(chars) || undefined;
	const talents = readTalents(chars);
	readString(chars);
	readString(chars);
	return { version, dataEnv, level, talents, items: readItems(chars) };
};

// Each item is its slot byte (128 marks an enchant, 64 a random enchant, 32 a second enchant), a two-byte item id,
// three bytes from version 4, then each id it marks in the same width.
const readLegacy = (version: number, bytes: number[]): WowheadHash => {
	const hash: WowheadHash = { version, talents: '', items: [] };
	if (version > 0) hash.level = bytes.shift() || undefined;
	if (version > 1) {
		const nibbles = bytes.splice(0, bytes.shift()).flatMap(byte => [byte >> 4, byte & 15]);
		let trees = 0;
		for (let n = 0; n < nibbles.length && trees < 3; n++) {
			if (nibbles[n] == 15) {
				hash.talents += '-';
				trees++;
			} else {
				hash.talents += `${nibbles[n]}`;
			}
		}
		hash.talents = hash.talents.replace(/-+$/, '');
		if (version > 2) bytes.splice(0, bytes.shift());
	}
	const readId = () => (version > 3 ? bytes.shift()! << 16 : 0) | (bytes.shift()! << 8) | bytes.shift()!;
	while (bytes.length >= 3) {
		const slot = bytes.shift()!;
		const item: WowheadHashItem = { slotId: slot & 31, itemId: readId(), enchantIds: [] };
		if (slot & 128) item.enchantIds.push(readId());
		if (slot & 64) item.randomEnchantId = readId();
		if (slot & 32) item.enchantIds = [item.enchantIds[0] ?? 0, readId()];
		hash.items.push(item);
	}
	return hash;
};

// Undefined for a version this reader does not know.
export const readWowheadHash = (hash: string): WowheadHash | undefined => {
	const version = ALPHABET.indexOf(hash[0]);
	if (version < 0 || version > WOWHEAD_HASH_VERSION) return undefined;
	if (version < LEGACY_FORMAT_BELOW) {
		const decoded = atob(hash.replace(/-/g, '+').replace(/_/g, '/'));
		const bytes = [...decoded].map(char => char.charCodeAt(0));
		return readLegacy(bytes.shift()!, bytes);
	}
	return readCurrent(
		version,
		[...hash.slice(1)].map(char => ALPHABET.indexOf(char)),
	);
};

export const writeWowheadHash = ({ dataEnv = 0, level = 0, talents, items }: Omit<WowheadHash, 'version'>): string => {
	const chars = [WOWHEAD_HASH_VERSION, ...writeNumber(dataEnv), ...writeNumber(0), ...writeNumber(level)];
	chars.push(...writeTalents(talents), ...writeNumber(0), ...writeNumber(0), ...writeNumber(items.length));
	[...items]
		.sort((a, b) => a.slotId - b.slotId)
		.forEach(item => {
			let enchantIds = item.enchantIds.slice(0, 3);
			while (enchantIds.length && !enchantIds[enchantIds.length - 1]) enchantIds = enchantIds.slice(0, -1);
			const randomEnchant = item.randomEnchantId ?? 0;
			const flags = (randomEnchant ? 128 : 0) | enchantIds.length;
			chars.push(...writeNumber(flags), ...writeNumber(item.slotId), ...writeNumber(item.itemId));
			if (randomEnchant) chars.push(...writeNumber((Math.abs(randomEnchant) << 1) | (randomEnchant < 0 ? 1 : 0)));
			enchantIds.forEach(id => chars.push(...writeNumber(id)));
		});
	const hash = chars.map(char => ALPHABET[char]).join('');
	// Wowhead adds a character after a trailing `_`, which a link would otherwise lose.
	return hash.endsWith('_') ? `${hash}${ALPHABET[0]}` : hash;
};
