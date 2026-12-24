import { AreaType, Class } from '@generated/proto/common';
import { UIEnchant, UIItem } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { ActionId } from '@sim/proto/action_id';
import { Database } from '@sim/proto/database';
import { EquippedItem } from '@sim/proto/equipped_item';
import { Gear } from '@sim/proto/gear';
import { enchantTooltipAnchor, itemTooltipAnchor, spellTooltipAnchor } from '@sim/proto/tooltips';
import { createSimStore, patchSlice } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { fireEvent, screen } from '@testing-library/react';
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';

const store = vi.hoisted(() => ({ currentStats: {}, talentsString: '' }) as Record<string, unknown>);
vi.mock('@sim/hooks/usePlayerStore', () => ({ usePlayerStore: (field: string) => store[field] }));
const ui = vi.hoisted(() => ({ staticTooltips: false }) as Record<string, unknown>);
vi.mock('@sim/hooks/useUiStore', () => ({ useUiStore: (field: string) => ui[field] }));

// The link is for a tooltip a tap opens; one the pointer opens names the click that opens the page.
const pointer = vi.hoisted(() => ({ hover: false }));
vi.mock('../../../../shared/pointer', async original => ({ ...(await original<object>()), hasHover: () => pointer.hover }));

const { SpellTooltipHost } = await import('./SpellTooltipHost');

const FIREBALL = 100;
const IMPROVED_REVENGE = 200;
const AGILITY_SPELL = 300;
const ELIXIR = 400;
const AGILITY_EFFECT = 50;

const TOOLTIPS = {
	spells: {
		[FIREBALL]: { n: 'Fireball', d: ['Hurls a fiery ball.'] },
		[IMPROVED_REVENGE]: { n: 'Improved Revenge', m: 3, d: ['Increases Revenge damage.'] },
		[AGILITY_SPELL]: { n: 'Enchant Gloves - Agility', d: ['Permanently enchants gloves.'] },
	},
	items: { [ELIXIR]: { n: 'Elixir of the Mongoose', q: 2 } },
	sets: {},
};

const ENCHANTS = [UIEnchant.create({ effectId: AGILITY_EFFECT, spellId: AGILITY_SPELL, name: 'Enchant Gloves - Agility' })];

const wowheadLink = () => screen.findByRole('link', { name: i18n.t('wowhead_link', { ns: 'tooltips' }) });

/** Taps the anchor and returns the link its tooltip shows. */
const linkOf = async (anchor: HTMLElement) => {
	fireEvent.click(anchor);
	return wowheadLink();
};

const renderHost = (anchors: React.ReactNode, simStore = createSimStore()) =>
	renderWithHost(
		<>
			{anchors}
			<SpellTooltipHost />
		</>,
		{ player: { getClass: () => Class.ClassWarrior }, sim: { store: simStore } },
	);

describe('SpellTooltipHost', () => {
	// The first hover loads the tooltip file, and the tooltip fills in once it arrives.
	beforeAll(() => {
		vi.stubGlobal('fetch', async (url: string) => ({ ok: true, json: async () => (url.endsWith('/tooltips.json') ? TOOLTIPS : {}) }));
	});

	beforeEach(() => {
		store.gear = new Gear({});
		pointer.hover = false;
		vi.spyOn(Database, 'getSync').mockReturnValue({
			lookupItemSpec: () => null,
			getItemById: () => undefined,
			getEnchantsByEffectId: (effectId: number) => ENCHANTS.filter(enchant => enchant.effectId === effectId),
		} as unknown as Database);
	});

	it('links a spell to the page its anchor links to, in a new tab', async () => {
		const href = ActionId.makeSpellUrl(FIREBALL);
		renderHost(<a href={href}>Fireball</a>);
		const link = await linkOf(screen.getByText('Fireball'));
		expect(link.getAttribute('href')).toBe(href);
		expect(link.getAttribute('target')).toBe('_blank');
		expect(link.getAttribute('rel')).toBe('noopener noreferrer');
	});

	it('links a talent to the page its anchor links to, at the rank taken', async () => {
		const href = ActionId.makeSpellUrl(IMPROVED_REVENGE, 2);
		renderHost(
			<a href={href} {...spellTooltipAnchor(IMPROVED_REVENGE, { talent: true })}>
				Improved Revenge
			</a>,
		);
		const link = await linkOf(screen.getByText('Improved Revenge'));
		expect(screen.getByTestId('talent-tooltip').contains(link)).toBe(true);
		expect(link.getAttribute('href')).toBe(href);
		expect(new URL(href).searchParams.get('rank')).toBe('2');
	});

	it('links a spell anchor with no link of its own to the spell’s page', async () => {
		renderHost(<span {...spellTooltipAnchor(FIREBALL)}>Fireball</span>);
		const link = await linkOf(screen.getByText('Fireball'));
		expect(link.getAttribute('href')).toContain(`/spell=${FIREBALL}`);
	});

	it('links an item to its page with its random suffix and enchant', async () => {
		renderHost(<span {...itemTooltipAnchor(ELIXIR, { randomSuffix: 7, enchant: 9 })}>Elixir</span>);
		const link = new URL((await linkOf(screen.getByText('Elixir'))).getAttribute('href')!);
		expect(link.pathname).toContain(`/item=${ELIXIR}`);
		expect(link.searchParams.get('bonus')).toBe('7');
		expect(link.searchParams.get('ench')).toBe('9');
	});

	it("lights an item's time of day chip at that time", async () => {
		const item = UIItem.create({ id: ELIXIR, areaTypes: [AreaType.AreaTypeDay, AreaType.AreaTypeNight], scalingOptions: { 0: {} } });
		Object.assign(Database.getSync(), { lookupItemSpec: () => new EquippedItem({ item }), getItemById: () => item });
		const simStore = createSimStore();
		patchSlice(simStore, 'encounter', { timeOfDay: AreaType.AreaTypeNight });
		renderHost(<span {...itemTooltipAnchor(ELIXIR)}>Elixir</span>, simStore);
		fireEvent.click(screen.getByText('Elixir'));
		expect((await screen.findAllByTestId('versus-tag')).map(tag => tag.dataset.state)).toEqual(['off', 'on']);
	});

	it('links an enchant to the spell that applies it', async () => {
		renderHost(<span {...enchantTooltipAnchor(ENCHANTS[0])}>Agility</span>);
		const link = await linkOf(screen.getByText('Agility'));
		expect(screen.getByTestId('enchant-tooltip').contains(link)).toBe(true);
		expect(link.getAttribute('href')).toContain(`/spell=${AGILITY_SPELL}`);
	});

	it('names the click that opens the page in place of the link with hover, where the pointer cannot reach it', async () => {
		pointer.hover = true;
		renderHost(<span {...spellTooltipAnchor(FIREBALL)}>Fireball</span>);
		fireEvent.mouseOver(screen.getByText('Fireball'));
		const tooltip = await screen.findByTestId('spell-tooltip');
		expect(tooltip.querySelector('a')).toBeNull();
		expect(tooltip.textContent).toContain(i18n.t('wowhead_hint', { ns: 'tooltips', key: 'Ctrl' }));
	});

	// The test's browser is no Apple system, so Ctrl is the key.
	describe('a Ctrl click on an anchor', () => {
		const open = vi.fn();
		beforeEach(() => {
			pointer.hover = true;
			open.mockReset();
			vi.stubGlobal('open', open);
		});

		it('opens its page in a new tab in place of its own click', () => {
			const ownClick = vi.fn();
			renderHost(
				<button type="button" onClick={ownClick} {...itemTooltipAnchor(ELIXIR, { randomSuffix: 7 })}>
					Elixir
				</button>,
			);
			expect(fireEvent.click(screen.getByText('Elixir'), { ctrlKey: true })).toBe(false);
			expect(open).toHaveBeenCalledWith(ActionId.makeItemUrl(ELIXIR, 7, 0), '_blank', 'noopener,noreferrer');
			expect(ownClick).not.toHaveBeenCalled();
		});

		it('leaves a click with the key of another system to the anchor', () => {
			const ownClick = vi.fn();
			renderHost(
				<button type="button" onClick={ownClick} {...spellTooltipAnchor(FIREBALL)}>
					Fireball
				</button>,
			);
			fireEvent.click(screen.getByText('Fireball'), { metaKey: true });
			expect(open).not.toHaveBeenCalled();
			expect(ownClick).toHaveBeenCalled();
		});

		it('leaves a link to the page to the browser, without its own click', () => {
			const ownClick = vi.fn();
			const href = ActionId.makeSpellUrl(FIREBALL);
			renderHost(
				<a href={href} onClick={ownClick}>
					Fireball
				</a>,
			);
			expect(fireEvent.click(screen.getByText('Fireball'), { ctrlKey: true })).toBe(true);
			// happy-dom follows the link through `window.open`, into the same tab. The host opens nothing.
			expect(open.mock.calls.filter(([, target]) => target !== '_self')).toEqual([]);
			expect(ownClick).not.toHaveBeenCalled();
		});

		it('leaves a plain click to the anchor', () => {
			const ownClick = vi.fn();
			renderHost(
				<button type="button" onClick={ownClick} {...spellTooltipAnchor(FIREBALL)}>
					Fireball
				</button>,
			);
			fireEvent.click(screen.getByText('Fireball'));
			expect(open).not.toHaveBeenCalled();
			expect(ownClick).toHaveBeenCalled();
		});
	});
});
