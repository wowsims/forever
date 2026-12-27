export const localizationStub = {
	translateBossAbilityKind: (kind: number) =>
		`settings_tab.encounter.planner.ability_kinds.${['spell_hit', 'strike', 'thrash', 'swing_timing', 'pulse', 'area_hit'][kind]}`,
	translateStat: (stat: unknown) => String(stat),
	translateGivenStat: (stat: unknown) => String(stat),
	translatePseudoStat: (pseudoStat: unknown) => String(pseudoStat),
	translateSpellSchool: (school: unknown) => String(school),
	translateMobType: (type: unknown) => `mob${type}`,
};

/** Renders a string as its last key segment and its options, so a test reads which string and values were picked. */
export const keySegmentI18n = {
	default: {
		t: (key: string, options?: Record<string, unknown>) => {
			const name = key.split('.').pop();
			return options ? `${name}(${Object.values(options).join(',')})` : name;
		},
	},
};
