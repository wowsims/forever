import { EXPORT_CATEGORY_OPTIONS } from '../../exporters/categories';
import type { ExportCategories } from '../../exporters/types';
import { CategoryPickerGrid } from '../CategoryPickerGrid';

export interface ExporterCategoryPickersProps {
	/** Written in place, so its identity has to hold. */
	categories: ExportCategories;
	/** Rung after a write, because the record is not a store and nothing else says it moved. */
	onChange: () => void;
}

export const ExporterCategoryPickers = ({ categories, onChange }: ExporterCategoryPickersProps) => (
	<CategoryPickerGrid
		options={EXPORT_CATEGORY_OPTIONS}
		idPrefix="link-exporter-"
		isTicked={category => categories[category]}
		onChange={(category, next) => {
			categories[category] = next;
			onChange();
		}}
	/>
);
