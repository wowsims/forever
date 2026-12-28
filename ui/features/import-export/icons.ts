import type { IconName } from '@ui-kit/Icon/types';

// A kit glyph, coloured by `className` when it is a site's mark, or a site's own logo by its root-absolute path, which keeps
// its colours.
export type ImportExportIconSpec = { name: IconName; className?: string } | { image: string };

// A source's own logo where it has one. The formats get a kit glyph. The menus and the dialogs' titles show the same
// one.
export const IMPORT_EXPORT_ICONS = {
	siml: { name: 'file-lines' },
	json: { name: 'file-code' },
	link: { name: 'link' },
	cli: { name: 'terminal' },
	pawn: { name: 'chess-pawn' },
	armory: { name: 'battle-net', className: 'text-battle-net' },
	addon: { image: '/forever/assets/img/WoW-Simulator-Icon.png' },
	wowhead: { image: '/forever/assets/img/wowhead_logo.png' },
	sixtyUpgrades: { image: '/forever/assets/img/sixty_upgrades_logo.png' },
} as const satisfies Record<string, ImportExportIconSpec>;
