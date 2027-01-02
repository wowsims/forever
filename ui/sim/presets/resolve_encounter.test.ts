import { Encounter, PresetEncounter, Target } from '@generated/proto/common';
import { describe, expect, it } from 'vitest';

import type { Sim } from '../sim';
import { resolvePresetEncounter } from './resolve_encounter';

describe('resolvePresetEncounter', () => {
	it("takes the database's fight length where it gives one, and else keeps the preset's own", () => {
		const boss = { targets: [{ path: 'Boss', target: Target.create({ level: 63 }) }] };
		const stored: Record<string, PresetEncounter> = {
			untimed: PresetEncounter.create(boss),
			timed: PresetEncounter.create({ ...boss, duration: 700, durationVariation: 200 }),
		};
		const sim = { db: { getPresetEncounter: (path: string) => stored[path], getNpc: () => null } } as unknown as Sim;
		const encounter = Encounter.create({ duration: 300, durationVariation: 20 });
		const length = (presetPath: string) => {
			const { duration, durationVariation } = resolvePresetEncounter({ name: 'Boss', presetPath, encounter }, sim)!.encounter!;
			return [duration, durationVariation];
		};
		expect(length('untimed')).toEqual([300, 20]);
		expect(length('timed')).toEqual([700, 200]);
	});
});
