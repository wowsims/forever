// Character import from the Blizzard Profile API, through the Armory Worker (workers/armory), which
// holds the Battle.net credentials and returns a trimmed character.
import { Class, EquipmentSpec, ItemSlot, ItemSpec, Profession, Race } from '@generated/proto/common';
import i18n from '@i18n/config';
import { ARMORY_API_URL } from '@sim/constants/other';
import type { Database } from '@sim/proto/database';
import { nameToProfession, nameToRace } from '@sim/proto/names';
import type { IndividualSimHost } from '@sim/sim_host';
import { classTalentsConfig } from '@sim/talents/factory';
import { serializeTalentsString } from '@sim/talents/talents_string';

import type { IndividualImport } from './finish_individual_import';
import { finishIndividualImport } from './finish_individual_import';
import { toastImportError } from './toast_import_error';

export const ARMORY_REGIONS = ['us', 'eu', 'kr', 'tw'] as const;
export type ArmoryRegion = (typeof ARMORY_REGIONS)[number];

// WoW Forever's rulesets, with the name the Profile API gives each. The game and the API call PvE Normal.
export const ARMORY_RULESETS = [
	{ key: 'pve', label: 'PvE', apiName: 'Normal' },
	{ key: 'pvp', label: 'PvP', apiName: 'PvP' },
	{ key: 'rp', label: 'RP', apiName: 'Roleplay' },
	{ key: 'rppvp', label: 'RPPvP', apiName: 'Roleplay PvP' },
	{ key: 'hardcore', label: 'Hardcore', apiName: 'Hardcore' },
] as const;
export type ArmoryRuleset = (typeof ARMORY_RULESETS)[number]['key'];

// Case and spaces aside, so `RoleplayPvP` from a log and `Roleplay PvP` from the API both match.
const normalizeRuleset = (text: string) => text.toLowerCase().replace(/\s+/g, '');

// A ruleset by its key, label or API name.
const findRuleset = (text: string) => {
	const wanted = normalizeRuleset(text);
	return ARMORY_RULESETS.find(ruleset => [ruleset.key, ruleset.label, ruleset.apiName].some(name => normalizeRuleset(name) == wanted));
};

// WoW Forever has no realms: a character is its region and its two-part name. A name can be taken on every ruleset,
// but the Profile API finds a character by region and name alone, so the ruleset only checks the character it found.
export interface ArmoryLookup {
	region: ArmoryRegion;
	// `First-Last`.
	name: string;
	// Without one, whichever character the API finds is imported.
	ruleset?: ArmoryRuleset;
}

// The Worker's response (`ArmoryCharacter` in workers/armory/src/character.ts).
interface ArmoryCharacter {
	name: string;
	surname: string;
	ruleset: string;
	level: number;
	classId: number;
	raceName: string;
	items: Array<{ slot: string; id: number; enchant?: number }>;
	talents: Array<{ spellId: number; talentId: number; rank: number }>;
	professions: string[];
}

// An Armory page: `https://worldofwarcraft.blizzard.com/en-us/forever/us/armory/character/lucenia-stormsong`.
const ARMORY_PAGE = /\/forever\/([a-z]{2})\/armory\/character\/([^/?#]+)/i;

// Reads a character as typed (`Lucenia Stormsong`, `Lucenia-Stormsong`), as the game writes it in logs with its
// ruleset after it (`Lucenia-Stormsong-Normal`), or as an Armory page URL, which names the region too. Name parts
// hold no hyphens or spaces in game, so a third part is never part of the name.
export const parseCharacterName = (input: string): { name: string; region?: ArmoryRegion; ruleset?: ArmoryRuleset } | null => {
	const page = input.match(ARMORY_PAGE);
	const region = page?.[1].toLowerCase() as ArmoryRegion | undefined;
	if (region && !ARMORY_REGIONS.includes(region)) return null;

	let typed = input;
	if (page) {
		try {
			typed = decodeURIComponent(page[2]);
		} catch {
			return null;
		}
	}
	const parts = typed
		.trim()
		.split(/[\s-]+/)
		.filter(Boolean);
	if (parts.length < 2 || parts.length > 3) return null;
	const ruleset = parts[2] && findRuleset(parts[2])?.key;
	return { name: parts.slice(0, 2).join('-'), ...(region ? { region } : {}), ...(ruleset ? { ruleset } : {}) };
};

// The query param a link uses to import a character on page load: `?armory=us/pve/Lucenia-Stormsong`, or without the
// ruleset, `?armory=us/Lucenia-Stormsong`.
const ARMORY_LINK_PARAM = 'armory';

const parseArmoryParam = (search: string): ArmoryLookup | null => {
	const value = new URLSearchParams(search).get(ARMORY_LINK_PARAM);
	const segments = value?.split('/').map(segment => segment.trim());
	if (!segments || segments.length < 2 || segments.length > 3) return null;

	const region = segments[0].toLowerCase() as ArmoryRegion;
	const parsed = parseCharacterName(segments[segments.length - 1]);
	if (!ARMORY_REGIONS.includes(region) || !parsed) return null;
	const ruleset = segments.length == 3 ? findRuleset(segments[1])?.key : parsed.ruleset;
	if (segments.length == 3 && !ruleset) return null;
	return { region, name: parsed.name, ...(ruleset ? { ruleset } : {}) };
};

const fetchArmoryCharacter = async ({ region, name }: ArmoryLookup): Promise<ArmoryCharacter> => {
	const path = [region, name].map(encodeURIComponent).join('/');
	let response: Response;
	try {
		response = await fetch(`${ARMORY_API_URL}/character/${path}`);
	} catch {
		throw new Error(i18n.t('import.armory.errors.unreachable', { url: ARMORY_API_URL }));
	}
	if (response.status == 404) throw new Error(i18n.t('import.armory.errors.not_found', { name: name.replace('-', ' '), region: region.toUpperCase() }));
	if (!response.ok) {
		const body = (await response.json().catch(() => null)) as { error?: string } | null;
		throw new Error(i18n.t('import.armory.errors.lookup_failed', { status: response.status, error: body?.error ?? '' }));
	}
	return response.json();
};

const ARMORY_SLOTS: Record<string, ItemSlot> = {
	HEAD: ItemSlot.ItemSlotHead,
	NECK: ItemSlot.ItemSlotNeck,
	SHOULDER: ItemSlot.ItemSlotShoulder,
	BACK: ItemSlot.ItemSlotBack,
	CHEST: ItemSlot.ItemSlotChest,
	WRIST: ItemSlot.ItemSlotWrist,
	HANDS: ItemSlot.ItemSlotHands,
	WAIST: ItemSlot.ItemSlotWaist,
	LEGS: ItemSlot.ItemSlotLegs,
	FEET: ItemSlot.ItemSlotFeet,
	FINGER_1: ItemSlot.ItemSlotFinger1,
	FINGER_2: ItemSlot.ItemSlotFinger2,
	TRINKET_1: ItemSlot.ItemSlotTrinket1,
	TRINKET_2: ItemSlot.ItemSlotTrinket2,
	MAIN_HAND: ItemSlot.ItemSlotMainHand,
	OFF_HAND: ItemSlot.ItemSlotOffHand,
	RANGED: ItemSlot.ItemSlotRanged,
};

const armoryToImport = (db: Database, character: ArmoryCharacter): IndividualImport => {
	// The proto Class values are the game's class ids. Race values are the sim's own, so race goes by name.
	const charClass = character.classId as Class;
	if (!Class[charClass] || charClass == Class.ClassUnknown) throw new Error(i18n.t('import.errors.cannot_parse_class'));

	const race = nameToRace(character.raceName);
	if (race == Race.RaceUnknown) throw new Error(i18n.t('import.errors.cannot_parse_race'));

	const missingItems: number[] = [];
	const missingEnchants: number[] = [];
	const equipmentSpec = EquipmentSpec.create();
	// Slot order, since the gear lookup fills a slot pair (rings, trinkets) in the order it is given.
	const slotted = character.items.filter(item => item.slot in ARMORY_SLOTS).sort((a, b) => ARMORY_SLOTS[a.slot] - ARMORY_SLOTS[b.slot]);
	// The gear lookup puts each item in the first free slot it fits, so without the main hand a one-hand off-hand
	// weapon would land there. It is listed as missing with the main hand instead.
	const mainHandMissing = slotted.some(item => item.slot == 'MAIN_HAND' && !db.getItemById(item.id));
	for (const item of slotted) {
		if (!db.getItemById(item.id) || (item.slot == 'OFF_HAND' && mainHandMissing)) {
			missingItems.push(item.id);
			continue;
		}
		const itemSpec = ItemSpec.create({ id: item.id, enchant: item.enchant ?? 0 });
		// Effect ids repeat across slots, so the enchant is checked the way the gear lookup reads it, for this item.
		if (item.enchant && !db.lookupItemSpec(itemSpec)?.enchant) {
			missingEnchants.push(item.enchant);
			itemSpec.enchant = 0;
		}
		equipmentSpec.items.push(itemSpec);
	}

	// Each Forever talent comes with its rank. Blizzard's talent id is the definition id (Convection is 134234 on the
	// Armory and in the trees). A spell id, when the API gives one, is matched over every tree first.
	const config = classTalentsConfig[charClass];
	const points = config.map(tree => tree.talents.map(() => 0));
	const talentConfigs = config.flatMap((tree, treeIdx) => tree.talents.map((talentConfig, talentIdx) => ({ talentConfig, treeIdx, talentIdx })));
	const missingTalents: string[] = [];
	for (const talent of character.talents) {
		const found =
			talentConfigs.find(({ talentConfig }) => !!talent.spellId && talentConfig.spellId == talent.spellId) ??
			talentConfigs.find(({ talentConfig }) => !!talentConfig.definitionId && talentConfig.definitionId == talent.talentId);
		if (!found) {
			missingTalents.push(talent.spellId ? `spell ${talent.spellId}` : `talent ${talent.talentId}`);
			continue;
		}
		points[found.treeIdx][found.talentIdx] = Math.min(Math.max(talent.rank, 0), found.talentConfig.maxPoints);
	}

	return {
		charClass,
		race,
		equipmentSpec,
		talentsStr: serializeTalentsString(points),
		// No talents at all is a profile the API did not serve, and would reset every talent of the saved settings.
		talentsMatchTrees: character.talents.length > 0,
		professions: character.professions.map(nameToProfession).filter(profession => profession != Profession.ProfessionUnknown),
		level: character.level,
		missingItems,
		missingEnchants,
		missingTalents,
	};
};

export const importArmoryCharacter = async (host: IndividualSimHost<any>, lookup: ArmoryLookup): Promise<void> => {
	const character = await fetchArmoryCharacter(lookup);
	const picked = ARMORY_RULESETS.find(ruleset => ruleset.key == lookup.ruleset);
	if (picked && normalizeRuleset(character.ruleset) != normalizeRuleset(picked.apiName)) {
		throw new Error(
			i18n.t('import.armory.errors.wrong_ruleset', {
				name: lookup.name.replace('-', ' '),
				found: findRuleset(character.ruleset)?.label ?? character.ruleset,
				picked: picked.label,
			}),
		);
	}
	await finishIndividualImport(host, armoryToImport(host.sim.db, character));
};

// A `?armory=` link imports that character over the saved settings, so it runs after they load.
export const importArmoryFromLink = (host: IndividualSimHost<any>) => {
	const lookup = parseArmoryParam(host.sim.env.location.search);
	if (!lookup) return;

	// Dropped first, so a reload or a link copied from the address bar does not import again.
	const url = new URL(window.location.href);
	url.searchParams.delete(ARMORY_LINK_PARAM);
	window.history.replaceState(window.history.state, '', url);

	importArmoryCharacter(host, lookup).catch(toastImportError);
};
