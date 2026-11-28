import { renderWithHost } from '@testing/react';
import { act, fireEvent, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { ArmoryImporterDialog } from './ArmoryImporterDialog';

const importArmoryCharacter = vi.hoisted(() => vi.fn());
vi.mock('../../importers/armory', async importOriginal => ({
	...(await importOriginal<typeof import('../../importers/armory')>()),
	importArmoryCharacter,
}));

const toasts = vi.hoisted(() => [] as Array<{ variant: string; body: unknown }>);
vi.mock('@ui-kit/Toast', async importOriginal => ({
	...(await importOriginal<typeof import('@ui-kit/Toast')>()),
	toastManager: {
		add: (options: { variant: string; body: unknown }) => {
			toasts.push(options);
			return '';
		},
		close: () => {},
	},
}));

const field = (testId: string) => screen.getByTestId(testId).querySelector('input')!;
const enter = (testId: string, text: string) => {
	const input = field(testId);
	fireEvent.input(input, { target: { value: text } });
	fireEvent.change(input, { target: { value: text } });
};
const clickImport = async () => {
	await act(async () => {
		fireEvent.click(screen.getByTestId('import-button'));
	});
};

describe('ArmoryImporterDialog', () => {
	beforeEach(() => {
		toasts.length = 0;
		importArmoryCharacter.mockReset().mockResolvedValue(undefined);
		localStorage.clear();
	});

	it('looks the character up by region, ruleset and name and closes', async () => {
		const onOpenChange = vi.fn();
		renderWithHost(<ArmoryImporterDialog open onOpenChange={onOpenChange} />);
		enter('armory-importer-name', 'Lucenia Stormsong');

		await clickImport();

		expect(importArmoryCharacter).toHaveBeenCalledWith(expect.anything(), { region: 'us', ruleset: 'pve', name: 'Lucenia-Stormsong' });
		expect(onOpenChange).toHaveBeenCalledWith(false);
	});

	it('fills the region and name from a pasted Armory page', async () => {
		renderWithHost(<ArmoryImporterDialog open onOpenChange={() => {}} />);
		enter('armory-importer-name', 'https://worldofwarcraft.blizzard.com/en-gb/forever/eu/armory/character/lucenia-stormsong/');

		expect(field('armory-importer-name').value).toBe('lucenia stormsong');
		await clickImport();
		expect(importArmoryCharacter).toHaveBeenCalledWith(expect.anything(), { region: 'eu', ruleset: 'pve', name: 'lucenia-stormsong' });
	});

	it('takes the ruleset from a name as logs write it', async () => {
		renderWithHost(<ArmoryImporterDialog open onOpenChange={() => {}} />);
		enter('armory-importer-name', 'Lucenia-Stormsong-PvP');

		await clickImport();

		expect(importArmoryCharacter).toHaveBeenCalledWith(expect.anything(), { region: 'us', ruleset: 'pvp', name: 'Lucenia-Stormsong' });
	});

	it('remembers the region and ruleset of the last lookup', async () => {
		localStorage.setItem('armory-importer-last-lookup', JSON.stringify({ region: 'kr', ruleset: 'rp' }));
		renderWithHost(<ArmoryImporterDialog open onOpenChange={() => {}} />);
		enter('armory-importer-name', 'Lucenia Stormsong');

		await clickImport();

		expect(importArmoryCharacter).toHaveBeenCalledWith(expect.anything(), { region: 'kr', ruleset: 'rp', name: 'Lucenia-Stormsong' });
	});

	// One saved before the ruleset picker, or before Forever dropped realms.
	it('reads an older saved lookup as PvE', async () => {
		localStorage.setItem('armory-importer-last-lookup', JSON.stringify({ region: 'kr', realm: 'ClassicBetaPvE2' }));
		renderWithHost(<ArmoryImporterDialog open onOpenChange={() => {}} />);
		enter('armory-importer-name', 'Lucenia Stormsong');

		await clickImport();

		expect(importArmoryCharacter).toHaveBeenCalledWith(expect.anything(), { region: 'kr', ruleset: 'pve', name: 'Lucenia-Stormsong' });
	});

	it('asks for a first and last name without looking anything up', async () => {
		renderWithHost(<ArmoryImporterDialog open onOpenChange={() => {}} />);
		enter('armory-importer-name', 'Lucenia');

		await clickImport();

		expect(importArmoryCharacter).not.toHaveBeenCalled();
		expect(toasts).toEqual([{ variant: 'error', body: 'import.armory.errors.missing_fields' }]);
	});

	it('shows a failed lookup as an error and stays open', async () => {
		importArmoryCharacter.mockRejectedValue(new Error('No character'));
		const onOpenChange = vi.fn();
		renderWithHost(<ArmoryImporterDialog open onOpenChange={onOpenChange} />);
		enter('armory-importer-name', 'Lucenia Stormsong');

		await clickImport();

		expect(toasts).toEqual([{ variant: 'error', body: 'import.error No character' }]);
		expect(onOpenChange).not.toHaveBeenCalled();
	});
});
