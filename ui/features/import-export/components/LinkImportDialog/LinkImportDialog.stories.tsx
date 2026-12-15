import { SimSettingCategories } from '@sim/constants/sim_settings';
import { LinkImportPrompt } from '@sim/state/link_import_prompt';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { withSimHost } from '@testing/storybook/fixtures/models';
import { fn } from 'storybook/test';

import { LinkImportDialog } from './LinkImportDialog';

const offered = (categories: SimSettingCategories[]) => {
	const prompt = new LinkImportPrompt();
	prompt.offer({ categories, resolve: fn() });
	return prompt;
};

const meta = {
	title: 'Features/ImportExport/LinkImport/Components/LinkImportDialog',
	component: LinkImportDialog,
	tags: ['autodocs'],
	decorators: [withSimHost()],
} satisfies Meta<typeof LinkImportDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/** A sim link that changes gear, talents and rotation. */
export const ThreeCategories: Story = {
	args: { prompt: offered([SimSettingCategories.Gear, SimSettingCategories.Talents, SimSettingCategories.Rotation]) },
};

/** A hand-written link can carry the UI settings category, which the exporter has no entry for. */
export const WithUiSettings: Story = {
	args: { prompt: offered([SimSettingCategories.Gear, SimSettingCategories.UISettings]) },
};
