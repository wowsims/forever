import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { ConfirmPopover } from '@ui-kit/ConfirmPopover';
import { ContentBlock } from '@ui-kit/ContentBlock';
import { FieldLabel, Input } from '@ui-kit/FormControl';
import { LocaleHtml, Tooltip } from '@ui-kit/Tooltip';
import type { ClassValue } from 'clsx';
import type { ReactNode } from 'react';
import { useCallback, useEffect, useId, useMemo, useRef, useState } from 'react';

import { SavedDataChip } from './SavedDataChip';
import type { SavedDataPanelEntry } from './types';

export interface SavedDataPanelProps<T> {
	title: string;
	label: string;
	nameLabel?: string;
	saveButtonText?: string;
	deleteLabel?: string;
	deleteConfirmMessage?: string;
	chooseNameAlert?: string;
	nameExistsAlert?: string;
	className?: ClassValue;
	headerChildren?: ReactNode;
	presets: Array<SavedDataPanelEntry<T>>;
	userData: Array<SavedDataPanelEntry<T>>;
	// Serialised form of the subject's live value, compared against each entry's `json`.
	currentJson: string;
	// Overrides that comparison where a JSON string cannot decide it: an Auto and an APL rotation can
	// serialise differently and still be the same rotation.
	isActive?: (entry: SavedDataPanelEntry<T>) => boolean;
	loadOnly?: boolean;
	// A node for an entry's hover tooltip; a nullish return keeps the entry's string `tooltip`. With this set the
	// chip tooltip keeps its border and background but has no padding and no width cap, the string fallback included,
	// so the node pads and sizes itself.
	renderEntryTooltip?: (entry: SavedDataPanelEntry<T>) => ReactNode;
	onLoad: (entry: SavedDataPanelEntry<T>) => void;
	onSave: (name: string) => void;
	onDelete: (entry: SavedDataPanelEntry<T>) => void;
}

export const SavedDataPanel = <T,>({
	title,
	label,
	nameLabel,
	saveButtonText,
	deleteLabel,
	deleteConfirmMessage,
	chooseNameAlert,
	nameExistsAlert,
	className,
	headerChildren,
	presets,
	userData,
	currentJson,
	isActive,
	loadOnly,
	renderEntryTooltip,
	onLoad,
	onSave,
	onDelete,
}: SavedDataPanelProps<T>) => {
	const tooltipId = useId();
	const chipTooltipId = useId();
	const nameInputId = useId();
	const [name, setName] = useState('');
	const [loadedName, setLoadedName] = useState<string | null>(null);
	const [problem, setProblem] = useState<string | null>(null);
	const createRef = useRef<HTMLDivElement>(null);

	const deleteText = deleteLabel ?? i18n.t('common.saved_data.delete_title', { label });

	const matchesCurrent = useCallback((entry: SavedDataPanelEntry<T>) => (isActive ? isActive(entry) : entry.json === currentJson), [isActive, currentJson]);

	// `isActive` can be a whole-tree proto comparison (rotations), so the match set is resolved once
	// per change of the entries or of the subject, not once per entry per render.
	const matches = useMemo(() => [...userData, ...presets].filter(matchesCurrent), [userData, presets, matchesCurrent]);

	// Without the loaded name a save under a new label would jump the highlight to whichever entry
	// happened to be last.
	const activeName = useMemo(() => {
		if (loadedName && matches.some(entry => entry.name === loadedName)) return loadedName;
		return matches.at(-1)?.name;
	}, [matches, loadedName]);

	useEffect(() => {
		if (activeName) setName(activeName);
	}, [activeName]);

	const handleLoad = useCallback(
		(entry: SavedDataPanelEntry<T>) => {
			onLoad(entry);
			entry.afterLoad?.();
			setLoadedName(entry.name);
			setName(entry.name);
		},
		[onLoad],
	);

	const handleSave = useCallback(() => {
		if (!name) {
			setProblem(chooseNameAlert ?? i18n.t('common.saved_data.choose_name', { label }));
			return;
		}
		if (presets.some(preset => preset.name === name)) {
			setProblem(nameExistsAlert ? nameExistsAlert.replace('{{name}}', () => name) : i18n.t('common.saved_data.name_exists', { label, name }));
			return;
		}
		onSave(name);
	}, [name, label, chooseNameAlert, nameExistsAlert, presets, onSave]);

	// The name goes in through a function, so a `$&` in it stays text.
	const deleteMessage = (entry: SavedDataPanelEntry<T>) =>
		deleteConfirmMessage
			? deleteConfirmMessage.replace('{{name}}', () => entry.name)
			: i18n.t('common.saved_data.delete_confirm', { label, name: entry.name });

	// A chip's anchor names its entry by section and position, since two entries can share a name or data.
	const entryTooltip = (key: string | null | undefined) => {
		if (!renderEntryTooltip || !key) return null;
		const [section, index] = key.split(':');
		const entry = (section === 'p' ? presets : userData)[Number(index)];
		return entry ? renderEntryTooltip(entry) : null;
	};

	const renderChip = (section: 'p' | 'u') => (entry: SavedDataPanelEntry<T>, index: number) => (
		<SavedDataChip
			key={entry.name}
			entry={entry}
			active={matches.includes(entry)}
			disabled={!!entry.disabled}
			deleteLabel={deleteText}
			deleteTooltipId={tooltipId}
			chipTooltipId={chipTooltipId}
			tooltipKey={renderEntryTooltip ? `${section}:${index}` : undefined}
			deleteMessage={deleteMessage(entry)}
			deleteConfirmLabel={i18n.t('common.delete')}
			onLoad={handleLoad}
			onDelete={entry.isPreset || loadOnly ? undefined : onDelete}
		/>
	);

	return (
		<>
			<ContentBlock className={className} config={{ header: { title } }} headerChildren={headerChildren}>
				<div className="ui-saved-data-container">
					{presets.length > 0 && (
						<div className="ui-saved-data-presets" data-testid="saved-data-presets">
							{presets.map(renderChip('p'))}
						</div>
					)}
					{userData.length > 0 && (
						<div className="ui-saved-data-custom" data-testid="saved-data-custom">
							{userData.map(renderChip('u'))}
						</div>
					)}
				</div>
				{!loadOnly && (
					<div ref={createRef} className="ui-saved-data-create-container">
						<FieldLabel htmlFor={nameInputId}>{nameLabel ?? label}</FieldLabel>
						<Input
							id={nameInputId}
							className="ui-saved-data-save-input"
							data-testid="saved-data-save-input"
							type="text"
							placeholder={i18n.t('common.name')}
							value={name}
							onChange={event => setName(event.target.value)}
						/>
						<Button className="ui-saved-data-save-button" data-testid="saved-data-save-button" onClick={handleSave}>
							{saveButtonText ?? i18n.t('common.saved_data.save_title', { label })}
						</Button>
					</div>
				)}
			</ContentBlock>
			<Tooltip id={tooltipId} content={deleteText} />
			<Tooltip
				id={chipTooltipId}
				place="bottom"
				maxWidth={renderEntryTooltip ? 'max-w-none' : undefined}
				padded={renderEntryTooltip ? false : undefined}
				render={({ content, activeAnchor }) => {
					const node = entryTooltip(activeAnchor?.getAttribute('data-tooltip-key'));
					if (node !== null && node !== undefined) return node;
					return typeof content === 'string' && content ? <LocaleHtml html={content} /> : null;
				}}
			/>
			<ConfirmPopover open={!!problem} onOpenChange={open => !open && setProblem(null)} anchor={createRef}>
				{problem}
			</ConfirmPopover>
		</>
	);
};
