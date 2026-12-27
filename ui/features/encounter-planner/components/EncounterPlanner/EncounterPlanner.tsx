import { ConnectedEncounterChoice } from '@features/encounter/components/EncounterChoice';
import { durationConfigs, executeConfigs } from '@features/encounter/components/EncounterPicker/utils/configs';
import { useMyEncounters } from '@features/encounter/hooks/useMyEncounters';
import { uniqueEncounterName } from '@features/encounter/model/my_encounters';
import { ConnectedNumberField, ConnectedStringField } from '@features/inputs/components/ConnectedTextField';
import { useListItems } from '@features/inputs/hooks/useListItems';
import { type AreaType, type Encounter as EncounterProto, EncounterPlan, type PresetTarget, Target } from '@generated/proto/common';
import i18n from '@i18n/config';
import { useSimHost } from '@sim/context/SimHostContext';
import { useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import { Encounter, remapPlanTargets } from '@sim/raid/encounter';
import { batch } from '@sim/state/batch';
import { subscribeEncounterField } from '@sim/state/subscriptions';
import { Button } from '@ui-kit/Button';
import { ConfirmPopover } from '@ui-kit/ConfirmPopover';
import { Dialog } from '@ui-kit/Dialog';
import { type ReactNode, type Ref, useMemo, useRef, useState } from 'react';

import { type PlanPreview, usePlanPreview } from '../../hooks/usePlanPreview';
import type { PlanEventKind, PlannerSelection } from '../../model/lanes';
import { addEvent } from '../../model/lanes';
import { type PlanIssue, validatePlan } from '../../model/validate';
import { encounterTargetContext, npcConfig, presetTargetConfig, targetsListConfig } from '../PlannerAddStats/utils/configs';
import { PlannerEventPanel, type PlannerTargetEditor } from '../PlannerEventPanel';
import { PlannerIssues } from '../PlannerIssues';
import { PlannerTimeline } from '../PlannerTimeline';
import { defaultWaveTemplate, nameConfig, plannerPresetTargets, plannerText } from './utils/configs';

export interface EncounterPlannerViewProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	/** The encounter's duration fields. The timeline is drawn against the base duration. */
	duration: ReactNode;
	/** The encounter choice: Custom, the spec's presets, My encounters and the saved encounters. */
	preset?: ReactNode;
	/** The execute proportions. */
	execute: ReactNode;
	plan: EncounterPlan;
	baseSeconds: number;
	selected?: PlannerSelection;
	issues: ReadonlyArray<PlanIssue>;
	targetNames: ReadonlyArray<string>;
	presetTargets: ReadonlyArray<PresetTarget>;
	/** A new add of a wave: the default template's copy. */
	newAdd: () => Target;
	targetEditor?: PlannerTargetEditor;
	panelRef?: Ref<HTMLElement>;
	onSelect: (selection: PlannerSelection | undefined) => void;
	onActivate: (selection: PlannerSelection) => void;
	onChange: (plan: EncounterPlan) => void;
	onAdd: (kind: PlanEventKind, targetIndex?: number) => void;
	onAddTarget: () => void;
	onSave: () => void;
	name: ReactNode;
	/** Shows Save as copy, which stores the encounter as a new entry of My encounters. */
	onSaveCopy?: () => void;
	/** Shows Delete, which asks inside the dialog before it removes the entry `deleteName` names. */
	onDelete?: () => void;
	deleteName?: string;
	/** Shows the preview above the timeline. */
	preview?: PlanPreview;
	/** Shows the Preview button, which opens and closes the preview. */
	onPreviewChange?: (previewing: boolean) => void;
}

export const EncounterPlannerView = ({
	open,
	onOpenChange,
	duration,
	preset,
	execute,
	plan,
	baseSeconds,
	selected,
	issues,
	targetNames,
	presetTargets,
	newAdd,
	targetEditor,
	panelRef,
	onSelect,
	onActivate,
	onChange,
	onAdd,
	onAddTarget,
	onSave,
	name,
	onSaveCopy,
	onDelete,
	deleteName,
	preview,
	onPreviewChange,
}: EncounterPlannerViewProps) => {
	const [deleteButton, setDeleteButton] = useState<HTMLButtonElement | null>(null);
	const [confirmingDelete, setConfirmingDelete] = useState(false);
	// Opening focuses the first row's add button: the first tabbable element would be a field in the header.
	const initialFocus = useRef<HTMLElement | null>(null);
	const findInitialFocus = (timeline: HTMLElement | null) => {
		initialFocus.current = timeline?.querySelector<HTMLElement>('[data-lane-add]') ?? null;
	};
	const fit = preview ? undefined : '';
	return (
		<Dialog
			open={open}
			onOpenChange={onOpenChange}
			initialFocus={initialFocus}
			testId="encounter-planner"
			size="full"
			scrollContents
			title={plannerText('title')}
			headerChildren={
				<div className="mx-4 flex min-w-0 flex-1 flex-wrap gap-2 max-md:mx-2 max-md:w-full max-md:flex-initial">
					<div className="flex min-w-0 gap-2 *:w-60 max-md:w-full max-md:flex-col max-md:*:w-full">
						{preset}
						{name}
					</div>
					<div className="grid min-w-0 grid-cols-2 gap-2 max-md:w-full md:flex md:*:w-32">
						{duration}
						{execute}
					</div>
				</div>
			}
			footer={
				<div className="flex w-full flex-wrap items-center gap-2">
					<PlannerIssues plan={plan} issues={issues} baseSeconds={baseSeconds} onSelect={onSelect} />
					{onDelete && (
						<>
							<Button ref={setDeleteButton} variant="danger" onClick={() => setConfirmingDelete(true)}>
								{plannerText('delete')}
							</Button>
							<ConfirmPopover
								open={confirmingDelete}
								onOpenChange={setConfirmingDelete}
								anchor={deleteButton}
								confirmLabel={plannerText('delete')}
								onConfirm={onDelete}
								testId="encounter-planner-delete-confirm">
								{plannerText('delete_confirm', { name: deleteName ?? '' })}
							</ConfirmPopover>
						</>
					)}
					<div className="ml-auto flex gap-2">
						<Button variant="outline-cancel" onClick={() => onOpenChange(false)}>
							{i18n.t('common.cancel')}
						</Button>
						{onSaveCopy && (
							<Button variant="outline-primary" onClick={onSaveCopy}>
								{plannerText('save_copy')}
							</Button>
						)}
						<Button variant="primary" onClick={onSave}>
							{plannerText('save')}
						</Button>
					</div>
				</div>
			}>
			{/* With the preview both halves fill the dialog. Without it each is as tall as what it holds. */}
			<div className="flex flex-1 gap-2 max-md:flex-col md:min-h-140">
				<div
					ref={findInitialFocus}
					data-fit={fit}
					className="flex min-w-0 flex-1 flex-col data-fit:self-start max-md:w-full max-md:flex-none md:max-h-full">
					<PlannerTimeline
						plan={plan}
						baseSeconds={baseSeconds}
						selected={selected}
						issues={issues}
						targetNames={targetNames}
						onSelect={onSelect}
						onActivate={onActivate}
						onChange={onChange}
						onAdd={onAdd}
						onAddTarget={onAddTarget}
						preview={preview}
						onPreviewChange={onPreviewChange}
					/>
				</div>
				<div data-fit={fit} className="flex w-88 shrink-0 flex-col data-fit:self-start max-md:w-full md:max-h-full">
					<PlannerEventPanel
						ref={panelRef}
						plan={plan}
						selected={selected}
						issues={issues}
						baseSeconds={baseSeconds}
						targetNames={targetNames}
						presetTargets={presetTargets}
						newAdd={newAdd}
						targetEditor={targetEditor}
						onChange={onChange}
						onSelect={onSelect}
					/>
				</div>
			</div>
		</Dialog>
	);
};

export interface EncounterPlannerProps {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	/** Opened on a new encounter from the +: Save adds it to My encounters, and Cancel loads this encounter back. */
	replaced?: EncounterProto;
}

interface EncounterSnapshot {
	name: string;
	myEncounter: boolean;
	duration: number;
	durationVariation: number;
	executeProportion20: number;
	executeProportion35: number;
	areaTypes: Array<AreaType>;
	zoneId: number;
	timeOfDay: AreaType;
	season: AreaType;
	inWater: boolean;
	targets: Array<Target>;
	plan: EncounterPlan;
}

const TARGET_LIST = targetsListConfig();

export const EncounterPlanner = ({ open, onOpenChange, replaced }: EncounterPlannerProps) => {
	const host = useSimHost();
	const encounter = host.sim.encounter;
	const myEncounters = useMyEncounters();
	// The first target follows the boss health keyframes on its row when it has some. Every other target follows these.
	const execute = useMemo(
		() =>
			executeConfigs().map((config, index) => ({
				...config,
				label: plannerText(['fields.execute_20', 'fields.execute_35'][index]),
				id: `encounter-planner-${config.id}`,
				labelTooltip: `${config.labelTooltip} ${plannerText('execute_boss_health')}`,
			})),
		[],
	);
	const baseSeconds = useStoreSubscribe(subscribeEncounterField(encounter, 'duration'), () => encounter.getDuration());
	const targets = useStoreSubscribe(subscribeEncounterField(encounter, 'targets'), () => encounter.getTargets());
	const targetNames = useMemo(() => targets.map((target, index) => target.name || plannerText('target_name', { number: index + 1 })), [targets]);
	const presetTargets = useMemo(() => plannerPresetTargets(encounter.sim.db.getAllPresetEncounters(), encounter.sim.db.getAllPresetTargets()), [encounter]);
	// The header's labels are short, so all its fields fit on one line.
	const duration = useMemo(
		() =>
			durationConfigs().map((config, index) => ({
				...config,
				label: plannerText(['header.length', 'header.length_variation'][index]),
				id: `encounter-planner-${config.id}`,
			})),
		[],
	);
	const nameField = useMemo(() => nameConfig(), []);
	const targetList = useListItems(encounter, TARGET_LIST);
	const { threat: threatMetrics } = useDisplayMetrics(encounter.sim);
	const panelRef = useRef<HTMLElement>(null);

	// Edits to the plan stay in the draft until Save. The header's fields and the target fields write to the store as they
	// change, so each opening snapshots them, and every close but Save puts them back.
	const [draft, setDraft] = useState(() => ({ plan: encounter.getPlan(), targets }));
	const [selected, setSelected] = useState<PlannerSelection>();
	const [snapshot, setSnapshot] = useState<EncounterSnapshot>();
	// What the planner edits: the encounter it opened on, or the one picked last in the header.
	const [origin, setOrigin] = useState<{ name: string; myEncounter: boolean }>();
	// A pick in the header ends a start from the +, though Cancel still puts back what the + replaced.
	const [picked, setPicked] = useState(false);
	const [openedWith, setOpenedWith] = useState(false);
	if (open !== openedWith) {
		setOpenedWith(open);
		if (open) {
			setSnapshot({
				name: encounter.getName(),
				myEncounter: encounter.isMyEncounter(),
				duration: encounter.getDuration(),
				durationVariation: encounter.getDurationVariation(),
				executeProportion20: encounter.getExecuteProportion20(),
				executeProportion35: encounter.getExecuteProportion35(),
				areaTypes: encounter.getAreaTypes(),
				zoneId: encounter.getZoneId(),
				timeOfDay: encounter.getTimeOfDay(),
				season: encounter.getSeason(),
				inWater: encounter.getInWater(),
				targets,
				plan: encounter.getPlan(),
			});
			setOrigin({ name: encounter.getName(), myEncounter: encounter.isMyEncounter() });
			setDraft({ plan: encounter.getPlan(), targets: encounter.getTargets() });
			setSelected(undefined);
			setPicked(false);
		}
	} else if (draft.targets !== targets) {
		// The store remaps its own plan when targets move. The draft follows the same way.
		setDraft({ plan: remapPlanTargets(draft.plan, draft.targets, targets), targets });
	}
	const issues = useMemo(() => validatePlan(draft.plan, targets.length), [draft.plan, targets.length]);
	const [previewing, setPreviewing] = useState(false);
	const preview = usePlanPreview(open && previewing, draft.plan);

	// An encounter picked here loads its own targets and plan, and the draft takes up that plan in place of its own. The
	// planner then edits what was loaded: an entry of My encounters is the entry Save updates, and a preset or a saved
	// encounter is no entry. Custom loads nothing, so the draft stays.
	const onEncounterLoad = () => {
		setDraft({ plan: encounter.getPlan(), targets: encounter.getTargets() });
		setOrigin({ name: encounter.getName(), myEncounter: encounter.isMyEncounter() });
		setSelected(undefined);
		setPicked(true);
	};

	const close = (nextOpen: boolean) => {
		if (!nextOpen && replaced) {
			encounter.fromProto(replaced);
		} else if (!nextOpen && snapshot) {
			batch(() => {
				encounter.setName(snapshot.name);
				encounter.setMyEncounter(snapshot.myEncounter);
				encounter.setDuration(snapshot.duration);
				encounter.setDurationVariation(snapshot.durationVariation);
				encounter.setExecuteProportion20(snapshot.executeProportion20);
				encounter.setExecuteProportion35(snapshot.executeProportion35);
				encounter.setAreaTypes(snapshot.areaTypes, snapshot.zoneId);
				encounter.setTimeOfDay(snapshot.timeOfDay);
				encounter.setSeason(snapshot.season);
				encounter.setInWater(snapshot.inWater);
				if (encounter.getTargets() !== snapshot.targets) encounter.setTargets(snapshot.targets);
				encounter.setPlan(snapshot.plan);
			});
		}
		onOpenChange(nextOpen);
	};

	const newAdd = () => Target.clone(defaultWaveTemplate(presetTargets, encounter.sim.raid.getTanks().length) ?? Encounter.defaultTargetProto());

	const add = (kind: PlanEventKind, targetIndex?: number) => {
		const next = EncounterPlan.clone(draft.plan);
		const ref = addEvent(next, kind, targetIndex);
		// The sim spawns a wave's adds from their templates, so a new wave starts with one add from the default template.
		if (kind === 'wave') next.addWaves[ref.index].adds = [newAdd()];
		setDraft(d => ({ ...d, plan: next }));
		setSelected(ref);
	};

	const selectTarget = (index: number) => setSelected({ kind: 'target', index });
	const appendTarget = (target: Target) => {
		targetList.append({
			...target,
			name: uniqueEncounterName(
				target.name,
				targets.map(({ name }) => name),
			),
		});
		selectTarget(targets.length);
	};
	const addTarget = () => appendTarget(TARGET_LIST.newItem());
	const selectedIndex = selected?.kind === 'target' ? selected.index : undefined;
	const targetFields = useMemo(() => {
		if (selectedIndex === undefined) return undefined;
		const context = encounterTargetContext(encounter, selectedIndex, `encounter-planner-target-${selectedIndex}`);
		return { context, identity: [npcConfig(context), presetTargetConfig(context)] };
	}, [encounter, selectedIndex]);
	const editTarget = (index: number, target: Target, { context, identity }: NonNullable<typeof targetFields>): PlannerTargetEditor => ({
		target,
		idPrefix: context.idPrefix,
		identity,
		threatMetrics,
		canRemove: targetList.canRemove(index),
		onModify: context.modifyTarget,
		onMove: direction => {
			targetList.move(index, direction < 0 ? index - 1 : index + 2);
			selectTarget(index + direction);
		},
		onCopy: () => appendTarget(Target.clone(target)),
		onRemove: () => {
			targetList.remove(index);
			setSelected(undefined);
		},
	});
	const selectedTarget = selectedIndex === undefined ? undefined : targets[selectedIndex];

	// The entry the planner edits: the encounter was marked as one when it opened or was picked in the header, under
	// the name it had then.
	const startedNew = !!replaced && !picked;
	const entry = origin?.myEncounter && !startedNew ? myEncounters.entries.find(entry => entry.name === origin.name) : undefined;

	// The list holds an entry without the mark, which the encounter takes once it is stored.
	const store = (replacing?: string) => {
		batch(() => {
			encounter.setPlan(draft.plan);
			const taken = myEncounters.entries.map(entry => entry.name).filter(name => name !== replacing);
			encounter.setName(uniqueEncounterName(encounter.getName() || i18n.t('settings_tab.encounter.new_encounter'), taken));
			encounter.setMyEncounter(true);
		});
		myEncounters.save(encounter.getName(), { ...encounter.toProto(), myEncounter: false }, replacing);
		onOpenChange(false);
	};

	// Save updates the entry the planner edits and adds the fight to My encounters when it was started from the +, has a
	// name (a typed one counts) or holds an event in any lane.
	const save = () => {
		encounter.setPlan(draft.plan);
		if (entry || startedNew || encounter.getName() || encounter.hasPlan()) return store(entry?.name);
		onOpenChange(false);
	};

	const deleteEntry = () => {
		myEncounters.remove(entry!.name);
		encounter.fromProto(host.individualConfig.defaults.encounter?.encounter ?? Encounter.defaultEncounterProto());
		onOpenChange(false);
	};

	return (
		<EncounterPlannerView
			open={open}
			onOpenChange={close}
			name={<ConnectedStringField modObject={encounter} config={nameField} />}
			duration={duration.map(config => (
				<ConnectedNumberField key={config.id} modObject={encounter} config={config} />
			))}
			preset={<ConnectedEncounterChoice id="encounter-planner-preset" onLoad={onEncounterLoad} />}
			execute={execute.map(config => (
				<ConnectedNumberField key={config.id} modObject={encounter} config={config} />
			))}
			newAdd={newAdd}
			plan={draft.plan}
			baseSeconds={baseSeconds}
			selected={selected}
			issues={issues}
			targetNames={targetNames}
			presetTargets={presetTargets}
			targetEditor={selected?.kind === 'target' && selectedTarget && targetFields ? editTarget(selected.index, selectedTarget, targetFields) : undefined}
			panelRef={panelRef}
			onSelect={setSelected}
			onActivate={() => panelRef.current?.focus()}
			onChange={plan => setDraft(d => ({ ...d, plan }))}
			onAdd={add}
			onAddTarget={addTarget}
			onSave={save}
			onSaveCopy={startedNew ? undefined : () => store()}
			onDelete={entry && deleteEntry}
			deleteName={entry?.name}
			preview={previewing ? preview : undefined}
			onPreviewChange={host.simDisabled ? undefined : setPreviewing}
		/>
	);
};
