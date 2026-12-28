import { BulkBuildBundle, BulkGearSetRef, BulkRotationRef, BulkTalentRef } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { CURRENT_REF } from '../../model/builds/bundles';
import type { SavedRef } from '../../model/builds/saved_refs';
import { BulkBundleDialog, type BulkBundleDialogProps } from './BulkBundleDialog';

beforeAll(() => {
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});

const ref = (name: string, preset = false): SavedRef => ({ name, preset });
const MINE = ref('Mine');
const MISSING_TALENTS = ref('Arms 31/20');
const GONE_GEAR: SavedRef = { name: 'Pre-BiS', preset: true, group: 'Prot' };

const options: BulkBundleDialogProps['options'] = {
	gearSets: [
		{ ref: CURRENT_REF, label: 'Current gear' },
		{ ref: ref('Raid set'), label: 'Raid set' },
	],
	talents: [
		{ ref: CURRENT_REF, label: 'Current talents' },
		{ ref: MINE, label: 'Mine' },
	],
	rotations: [
		{ ref: CURRENT_REF, label: 'Current rotation' },
		{ ref: ref('Arms APL', true), label: 'Arms APL' },
	],
	character: [
		{ ref: CURRENT_REF, label: 'Current settings' },
		{ ref: ref('Raid night'), label: 'Raid night' },
	],
	consumables: [
		{ ref: CURRENT_REF, label: 'Current settings' },
		{ ref: ref('Cheap farm'), label: 'Cheap farm' },
	],
	buffs: [
		{ ref: CURRENT_REF, label: 'Current settings' },
		{ ref: ref('Full raid'), label: 'Full raid' },
	],
};

const bundle = (gearSet: SavedRef, talents: SavedRef) =>
	BulkBuildBundle.create({
		name: 'Orc Arms',
		checked: true,
		gearSet: BulkGearSetRef.create({ name: gearSet.name, preset: gearSet.preset, group: gearSet.group ?? '' }),
		talents: BulkTalentRef.create({ name: talents.name, preset: talents.preset }),
		rotation: BulkRotationRef.create({ name: 'Arms APL', preset: true }),
	});

const renderDialog = (props: Partial<BulkBundleDialogProps>) => {
	const onSave = vi.fn();
	render(
		<BulkBundleDialog
			open
			bundle={bundle(ref('Raid set'), MISSING_TALENTS)}
			options={options}
			takenLabels={[]}
			missing={[]}
			onSave={onSave}
			onClose={vi.fn()}
			{...props}
		/>,
	);
	return onSave;
};

const talentsMissing: BulkBundleDialogProps['missing'] = [{ part: 'talents', ref: MISSING_TALENTS, kind: 'missing', others: 2 }];

const pick = async (picker: RegExp, option: string) => {
	await userEvent.click(screen.getByRole('combobox', { name: picker }));
	await userEvent.click(screen.getByRole('option', { name: option }));
};

const pickMine = () => pick(/Talents/, 'Mine');

const labelOf = (combobox: HTMLElement) => document.querySelector(`label[for="${combobox.id}"]`)?.textContent;

describe('BulkBundleDialog', () => {
	it('keeps a missing pick marked and blocks Save until a replacement is picked', async () => {
		renderDialog({ missing: talentsMissing });
		const trigger = screen.getByRole('combobox', { name: /Talents/ });
		expect(trigger.textContent).toContain('Arms 31/20 (missing)');
		expect(trigger.getAttribute('aria-invalid')).toBe('true');
		expect(screen.getByRole('button', { name: 'Save' }).hasAttribute('disabled')).toBe(true);
	});

	it('repairs the other bundles missing the part when the box stays ticked', async () => {
		const onSave = renderDialog({ missing: talentsMissing });
		await pickMine();
		const box = screen.getByRole('checkbox', { name: 'Also use it in 2 other bundles missing "Arms 31/20"' });
		expect(box.getAttribute('aria-checked')).toBe('true');
		await userEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(onSave).toHaveBeenCalledTimes(1);
		const [saved, repairs] = onSave.mock.calls[0];
		expect(saved.talents).toMatchObject({ name: 'Mine', preset: false });
		expect(repairs).toEqual([{ part: 'talents', from: MISSING_TALENTS, to: MINE }]);
	});

	it('repairs nothing else when the box is unticked', async () => {
		const onSave = renderDialog({ missing: talentsMissing });
		await pickMine();
		await userEvent.click(screen.getByRole('checkbox', { name: 'Also use it in 2 other bundles missing "Arms 31/20"' }));
		await userEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(onSave.mock.calls[0][0].talents).toMatchObject({ name: 'Mine', preset: false });
		expect(onSave.mock.calls[0][1]).toEqual([]);
	});

	it('offers no repair of the other bundles when the replacement is Current', async () => {
		const onSave = renderDialog({ missing: talentsMissing });
		await userEvent.click(screen.getByRole('combobox', { name: /Talents/ }));
		await userEvent.click(screen.getByRole('option', { name: 'Current talents' }));
		expect(screen.queryByRole('checkbox')).toBeNull();
		await userEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(onSave.mock.calls[0][1]).toEqual([]);
	});

	it('lists the gear set, talents and rotation pickers, then one per settings group', () => {
		renderDialog({ bundle: null });
		const dialog = screen.getByTestId('bulk-bundle-dialog');

		expect(within(dialog).getAllByRole('combobox').map(labelOf)).toEqual([
			'Gear set',
			'Talents',
			'Rotation',
			'Character',
			'Consumables',
			'Buffs & Debuffs',
		]);
	});

	it('saving with a Consumables pick stores that ref and leaves `settings` unset', async () => {
		const onSave = renderDialog({ bundle: null });

		await pick(/Consumables/, 'Cheap farm');
		await userEvent.click(screen.getByRole('button', { name: 'Save' }));

		const [saved] = onSave.mock.calls[0];
		expect(saved.consumables).toMatchObject({ name: 'Cheap farm', preset: false });
		expect(saved.character).toMatchObject({ name: '', preset: false });
		expect(saved.buffs).toMatchObject({ name: '', preset: false });
		expect(saved.settings).toBeUndefined();
	});

	it('shows an unavailable pick without blocking Save, and keeps it', async () => {
		const onSave = renderDialog({
			bundle: bundle(GONE_GEAR, MINE),
			missing: [{ part: 'gearSet', ref: GONE_GEAR, kind: 'unavailable', others: 0 }],
		});
		const trigger = screen.getByRole('combobox', { name: /Gear set/ });
		expect(trigger.textContent).toContain('Pre-BiS (Prot) (not available)');
		expect(trigger.getAttribute('aria-invalid')).not.toBe('true');
		await userEvent.type(screen.getByTestId('bulk-bundle-name'), 'Renamed');
		await userEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(onSave.mock.calls[0][0].gearSet).toMatchObject({ name: 'Pre-BiS', preset: true, group: 'Prot' });
		expect(onSave.mock.calls[0][1]).toEqual([]);
	});

	describe('names', () => {
		const withName = { bundle: bundle(ref('Raid set'), MINE), takenLabels: ['Current bundle', 'Fury raid'] };
		const nameField = () => screen.getByRole('textbox', { name: 'Name' });

		it('shows the label the picks give the bundle as the name’s placeholder, following the picks', async () => {
			renderDialog({ ...withName, bundle: null });

			expect(nameField().getAttribute('placeholder')).toBe('Current gear · Current talents · Current rotation · Current settings');
			await pickMine();
			expect(nameField().getAttribute('placeholder')).toBe('Current gear · Mine · Current rotation · Current settings');
			await pick(/Character/, 'Raid night');
			await pick(/Buffs & Debuffs/, 'Full raid');
			expect(nameField().getAttribute('placeholder')).toBe('Current gear · Mine · Current rotation · Raid night / Current settings / Full raid');
		});

		it('keeps Save off while the name is another bundle’s label, whatever its case and spaces, and says so', async () => {
			renderDialog(withName);
			const save = screen.getByTestId('bulk-bundle-save');

			await userEvent.clear(nameField());
			await userEvent.type(nameField(), ' fury RAID ');

			expect(save.hasAttribute('disabled')).toBe(true);
			expect(nameField().getAttribute('aria-invalid')).toBe('true');
			expect(screen.getByText('Name already used')).toBeTruthy();

			await userEvent.type(nameField(), '2');

			expect(save.hasAttribute('disabled')).toBe(false);
			expect(screen.queryByText('Name already used')).toBeNull();
		});

		it('saves the name trimmed on Enter', async () => {
			const onSave = renderDialog(withName);

			await userEvent.clear(nameField());
			await userEvent.type(nameField(), '  Arms main  {Enter}');

			expect(onSave).toHaveBeenCalledWith(expect.objectContaining({ name: 'Arms main' }), []);
		});
	});
});
