import type { ArmorType } from '@generated/proto/common';
import { type DatabaseFilters, FactionFilter, type UIZone } from '@generated/proto/ui';
import { Sim } from '@sim/sim';

/**
 * Puts every filter the gear filters menu edits back on its default, on every slot. The favorites, the stats each
 * panel shows, the 1H and 2H toggles and the consumable and enchant pickers' settings stay.
 */
export const resetGearFilters = (filters: DatabaseFilters, armorTypes: ReadonlyArray<ArmorType>) => {
	filters.minIlvl = 0;
	filters.maxIlvl = 0;
	filters.maxRequiredLevel = 0;
	filters.factionFilter = FactionFilter.FactionFilterRace;
	filters.newlyDiscoveredOnly = false;
	filters.itemQualities = [];
	filters.itemStats = [];
	filters.sources = Sim.ALL_SOURCES.slice();
	filters.hideWorldDrops = false;
	filters.hiddenRaidZoneIds = [];
	filters.areaTypes = [];
	filters.mobTypes = [];
	filters.creatureFamilies = [];
	filters.armorTypes = armorTypes.slice();
	filters.weaponTypes = Sim.ALL_WEAPON_TYPES.slice();
	filters.rangedWeaponTypes = Sim.ALL_RANGED_WEAPON_TYPES.slice();
	filters.minMhWeaponSpeed = 0;
	filters.maxMhWeaponSpeed = 0;
	filters.minOhWeaponSpeed = 0;
	filters.maxOhWeaponSpeed = 0;
	filters.minRangedWeaponSpeed = 0;
	filters.maxRangedWeaponSpeed = 0;
};

/**
 * How many filters stand off their default and so narrow the item list. The armor and weapon type lists, whose
 * defaults follow the class, are not counted, and neither is a hidden raid the menu no longer lists.
 */
export const activeFilterCount = (filters: DatabaseFilters, raidZones: ReadonlyArray<UIZone>): number =>
	[
		filters.areaTypes.length,
		filters.mobTypes.length,
		filters.creatureFamilies.length,
		filters.itemStats.length,
		filters.itemQualities.length,
		filters.newlyDiscoveredOnly,
		filters.minIlvl,
		filters.maxIlvl,
		filters.maxRequiredLevel,
		filters.sources.length < Sim.ALL_SOURCES.length || filters.hideWorldDrops,
		raidZones.some(zone => filters.hiddenRaidZoneIds.includes(zone.id)),
	].filter(Boolean).length;
