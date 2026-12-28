// Every spell id the rotation names.
export const spellIds = (json: unknown): Array<number> => {
	if (Array.isArray(json)) return json.flatMap(spellIds);
	if (json === null || typeof json !== 'object') return [];
	const { spellId } = json as { spellId?: unknown };
	if (typeof spellId === 'number') return [spellId];
	return Object.values(json).flatMap(spellIds);
};

export const count = (json: unknown, id: number) => spellIds(json).filter(spellId => spellId === id).length;
