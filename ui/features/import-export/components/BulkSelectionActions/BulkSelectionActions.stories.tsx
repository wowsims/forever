import type { Meta, StoryObj } from '@storybook/react-vite';
import { withSimHost } from '@testing/storybook/fixtures/models';

import { BulkSelectionActions } from './BulkSelectionActions';

const meta = {
	title: 'Features/ImportExport/Components/BulkSelectionActions',
	component: BulkSelectionActions,
	tags: ['autodocs'],
	decorators: [withSimHost()],
} satisfies Meta<typeof BulkSelectionActions>;

export default meta;
type Story = StoryObj<typeof meta>;

/** The buttons at the end of the batch tab's Setup and Results row. */
export const Default: Story = {};
