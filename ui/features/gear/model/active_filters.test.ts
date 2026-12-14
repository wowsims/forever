import { AreaType, CreatureFamily, ItemQuality, MobType, Stat } from '@generated/proto/common';
import { DatabaseFilters, UIZone } from '@generated/proto/ui';
import { Sim } from '@sim/sim';
import { describe, expect, it } from 'vitest';

import { activeFilterCount } from './active_filters';

const defaults = (changes: Partial<DatabaseFilters> = {}) => DatabaseFilters.create({ sources: Sim.ALL_SOURCES.slice(), ...changes });
const RAID_ZONES = [UIZone.create({ id: 1 }), UIZone.create({ id: 2 }), UIZone.create({ id: 3 })];
const count = (filters: DatabaseFilters) => activeFilterCount(filters, RAID_ZONES);

describe('activeFilterCount', () => {
	it('counts none while every filter stands on its default', () => {
		expect(count(defaults())).toBe(0);
	});

	it('counts a filter once, however many picks it holds', () => {
		expect(count(defaults({ areaTypes: [AreaType.AreaTypeDesert, AreaType.AreaTypeSnowy] }))).toBe(1);
		expect(count(defaults({ mobTypes: [MobType.MobTypeUndead], creatureFamilies: [CreatureFamily.CreatureFamilyPlant] }))).toBe(2);
		expect(count(defaults({ itemStats: [Stat.StatStrength, Stat.StatStamina] }))).toBe(1);
		expect(count(defaults({ itemQualities: [ItemQuality.ItemQualityRare, ItemQuality.ItemQualityEpic] }))).toBe(1);
	});

	it('counts the raids once with one or several unticked, and the sources once for an unticked source or the world drops', () => {
		expect(count(defaults({ hiddenRaidZoneIds: [1] }))).toBe(1);
		expect(count(defaults({ hiddenRaidZoneIds: [1, 2, 3] }))).toBe(1);
		expect(count(defaults({ sources: Sim.ALL_SOURCES.slice(1) }))).toBe(1);
		expect(count(defaults({ hideWorldDrops: true }))).toBe(1);
		expect(count(defaults({ sources: Sim.ALL_SOURCES.slice(2), hideWorldDrops: true }))).toBe(1);
	});

	it('counts no hidden raid the menu does not list', () => {
		expect(count(defaults({ hiddenRaidZoneIds: [99] }))).toBe(0);
	});

	it('counts the newly discovered flag and each level bound that is set', () => {
		expect(count(defaults({ newlyDiscoveredOnly: true, minIlvl: 40, maxIlvl: 80, maxRequiredLevel: 60 }))).toBe(4);
	});
});
