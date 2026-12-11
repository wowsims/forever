import * as PresetUtils from '@app/preset_utils';
import { Spec } from '@generated/proto/common';

import DefaultApl from './apls/default.apl.siml';
import DefaultsJson from './defaults.siml';
import DefaultGear from './gear_sets/default.gear.siml';

// The spec's defaults, from defaults.siml.
export const Defaults = PresetUtils.specDefaultsFromSettings(Spec.SpecTankShaman, DefaultsJson);

export const APL_PRESET = PresetUtils.makePresetAPLRotation('Default', DefaultApl);

export const GEAR_DEFAULT = PresetUtils.makePresetGear('Default', DefaultGear, {
	devOnly: true,
	tooltip: 'Phase 1 mail and leather with stamina, defense and avoidance, and a shield. A placeholder until the tank gear is known.',
});

export const DefaultTalents = PresetUtils.makePresetTalents('Default', Defaults.talents);
