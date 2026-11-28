// The request path and the trimmed character the Worker returns. Pure, so the tests run without the
// Workers runtime.

export const REGIONS = ['us', 'eu', 'kr', 'tw'] as const;
export type Region = (typeof REGIONS)[number];

export interface CharacterRequest {
	region: Region;
	// WoW Forever has no realms: a character is its region and its lowercase `first-last` name.
	slug: string;
}

// What the sim's Armory importer reads. Blizzard's own shapes stay inside this Worker.
export interface ArmoryCharacter {
	name: string;
	surname: string;
	// The ruleset the character plays on (Normal, PvP, ...), which takes the place of a realm.
	ruleset: string;
	level: number;
	classId: number;
	raceName: string;
	items: Array<{ slot: string; id: number; enchant?: number }>;
	// `talentId` is Blizzard's talent id, which the Armory shows to be the game files' TraitDefinition id.
	talents: Array<{ spellId: number; talentId: number; rank: number }>;
	professions: string[];
}

export class BadRequestError extends Error {}

// Accepts `/character/<region>/<name>`, where the name is `First-Last` or `First Last`.
export const parseCharacterPath = (pathname: string): CharacterRequest => {
	const match = pathname.match(/^\/character\/([^/]+)\/([^/]+)\/?$/);
	if (!match) throw new BadRequestError('Expected /character/<region>/<name>');

	const decode = (segment: string): string => {
		try {
			return decodeURIComponent(segment).trim();
		} catch {
			throw new BadRequestError(`Cannot decode '${segment}'`);
		}
	};
	const [region, name] = match.slice(1).map(decode);
	if (!(REGIONS as readonly string[]).includes(region.toLowerCase())) throw new BadRequestError(`Unknown region '${region}'`);

	// Name parts hold no hyphens or spaces in game, so either separates first from last. The Profile API finds a
	// Forever character only by both, lowercase and joined with a hyphen.
	const nameParts = name.split(/[\s-]+/).filter(part => part);
	if (nameParts.length != 2) throw new BadRequestError(`Expected a first and last name, not '${name}'`);

	return { region: region.toLowerCase() as Region, slug: nameParts.join('-').toLowerCase() };
};

export const characterProfilePath = ({ slug }: CharacterRequest): string => `/profile/wow/character/${encodeURIComponent(slug)}`;

// The Profile API fields this Worker reads, as the profile-forever namespace returns them.
interface Ref {
	id: number;
	name?: string;
}

export interface ProfileSummary {
	name: string;
	surname?: string;
	level: number;
	character_class: Ref;
	race: Ref;
	ruleset?: Ref;
}

export interface ProfileEquipment {
	equipped_items?: Array<{
		item: Ref;
		slot: { type: string };
		enchantments?: Array<{ enchantment_id: number; enchantment_slot?: { id: number; type?: string } }>;
	}>;
}

export interface ProfileSpecializations {
	specialization_groups?: Array<{
		is_active?: boolean;
		specializations?: Array<{
			talents?: Array<{ talent?: Ref; spell_tooltip?: { spell?: Ref }; talent_rank?: number }>;
		}>;
	}>;
}

export interface ProfileProfessions {
	primaries?: Array<{ profession: Ref }>;
}

// The permanent enchant (enchanting, armor kits, ...) sits in enchantment slot 0; other slots hold temporary enchants.
const PERMANENT_ENCHANT_SLOT = 0;

export const trimCharacter = (
	summary: ProfileSummary,
	equipment: ProfileEquipment,
	specializations: ProfileSpecializations,
	professions: ProfileProfessions | null,
): ArmoryCharacter => {
	const groups = specializations.specialization_groups ?? [];
	const activeGroup = groups.find(group => group.is_active) ?? groups[0];

	return {
		name: summary.name,
		surname: summary.surname ?? '',
		ruleset: summary.ruleset?.name ?? '',
		level: summary.level,
		classId: summary.character_class.id,
		raceName: summary.race.name ?? '',
		items: (equipment.equipped_items ?? []).map(item => {
			const enchant = item.enchantments?.find(e => (e.enchantment_slot?.id ?? PERMANENT_ENCHANT_SLOT) == PERMANENT_ENCHANT_SLOT)?.enchantment_id;
			return { slot: item.slot.type, id: item.item.id, ...(enchant ? { enchant } : {}) };
		}),
		talents: (activeGroup?.specializations ?? []).flatMap(spec =>
			(spec.talents ?? []).map(talent => ({
				spellId: talent.spell_tooltip?.spell?.id ?? 0,
				talentId: talent.talent?.id ?? 0,
				rank: talent.talent_rank ?? 1,
			})),
		),
		professions: (professions?.primaries ?? []).map(p => p.profession.name ?? '').filter(name => name),
	};
};
