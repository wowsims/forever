import { SimHostProvider } from '@sim/context/SimHostContext';
import type { Player } from '@sim/player/player';
import type { TalentsConfig } from '@sim/talents/config';
import { newTalentsConfig } from '@sim/talents/config';
import { mageTalentsConfig } from '@sim/talents/mage';
import { fireEvent, render } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('@sim/hooks/useActionId', () => ({
	useActionId: () => ({ iconUrl: '', name: '', href: '', ready: true }),
}));

const { TalentsPicker } = await import('./TalentsPicker');

type Fake = Record<string, never>;

const COLS = 4;

const tree = (name: string) => ({
	name,
	backgroundUrl: `${name}.jpg`,
	talents: Array.from({ length: 5 * COLS }, (_, index) => ({
		fieldName: `talent${index}`,
		fancyName: `Talent ${index}`,
		location: { rowIdx: Math.floor(index / COLS), colIdx: index % COLS },
		spellId: 100 * index + 1,
		maxPoints: 5,
	})),
});

const trees: TalentsConfig<Fake> = newTalentsConfig<Fake>([tree('First'), tree('Second'), tree('Third')]);

let talentsString: string;
const setValue = vi.fn((_player: Player<any>, next: string) => {
	talentsString = next;
});

const mount = (pickerTrees: TalentsConfig<any> = trees) => {
	const player = { getTalentsString: () => talentsString } as unknown as Player<any>;
	const host = { player } as never;
	const config = {
		id: 'talents-picker',
		trees: pickerTrees,
		getValue: () => talentsString,
		setValue,
	};
	return render(
		<SimHostProvider host={host}>
			<TalentsPicker config={config} />
		</SimHostProvider>,
	);
};

const talents = () => Array.from(document.querySelectorAll<HTMLAnchorElement>('[data-testid="talent-picker-root"]'));
const remaining = () => document.querySelector('label')!.textContent!.match(/\d+$/)?.[0];

beforeEach(() => {
	vi.useFakeTimers();
	talentsString = '';
	setValue.mockClear();
});

afterEach(() => {
	vi.useRealTimers();
});

describe('TalentsPicker container', () => {
	it('counts down from the point cap across every tree', () => {
		talentsString = '5-5-5';
		mount();
		expect(remaining()).toBe('36');
	});
});

describe('TalentsPicker round trip', () => {
	// A valid Forever mage build: 51 points, Fire left empty so the codec's empty-run
	// handling stays covered.
	const MAGE_DEFAULT = '250205223100311531--05352';

	it('hands a real Forever default back byte-identically, empty middle tree and all', () => {
		talentsString = MAGE_DEFAULT;
		mount(mageTalentsConfig);

		expect(remaining()).toBe('0');
		fireEvent.mouseDown(talents()[0], { button: 0 });
		expect(setValue).toHaveBeenLastCalledWith(expect.anything(), MAGE_DEFAULT);
	});

	it('restores the original string after a point is taken back and re-spent', () => {
		talentsString = MAGE_DEFAULT;
		mount(mageTalentsConfig);

		// Most spent talents are load-bearing in a full build. This finds one the rules actually let go.
		const freeable = talents().findIndex((el, idx) => {
			if (Number(el.dataset.points) === 0) return false;
			fireEvent.mouseDown(talents()[idx], { button: 2 });
			return talentsString !== MAGE_DEFAULT;
		});
		expect(freeable).toBeGreaterThanOrEqual(0);

		fireEvent.mouseDown(talents()[freeable], { button: 0 });
		expect(talentsString).toBe(MAGE_DEFAULT);
	});
});
