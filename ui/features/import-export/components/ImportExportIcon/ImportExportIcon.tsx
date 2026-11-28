import { Icon } from '@ui-kit/Icon';
import clsx from 'clsx';
import type { ReactNode } from 'react';

import type { ImportExportIcon as ImportExportIconSpec } from '../../icons';

export interface ImportExportIconProps {
	icon: ImportExportIconSpec;
	/** The square every glyph and logo fills, so a column of them lines up. */
	className?: string;
}

export const ImportExportIcon = ({ icon, className = 'size-4' }: ImportExportIconProps) =>
	'image' in icon ? (
		<img src={icon.image} className={clsx('shrink-0 object-contain', className)} alt="" />
	) : (
		<Icon name={icon.name} className={clsx('shrink-0', className, icon.className)} />
	);

/** A dialog title led by its source's icon, the size the menu shows it at. */
export const ImportExportTitle = ({ title, icon }: { title: ReactNode; icon?: ImportExportIconSpec }) =>
	icon ? (
		<span className="flex items-center gap-2">
			<ImportExportIcon icon={icon} />
			{title}
		</span>
	) : (
		title
	);
