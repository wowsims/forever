import { AplProvider, useApl } from '@features/apl/context/AplContext';
import { useAplInput } from '@features/apl/hooks/useAplInput';
import { valueListGroup } from '@features/apl/model/apply_move';
import { newKindImpl } from '@features/apl/model/field_specs';
import { type Joiner, JOINERS, joinerWord } from '@features/apl/model/joiners';
import { valueKindOptions } from '@features/apl/model/kind_options';
import { swapValueKind } from '@features/apl/model/kind_swap';
import { pathChoices } from '@features/apl/model/submenus';
import { type APLValueKind, type ValidAPLValueKind, valueKinds } from '@features/apl/model/value_kinds';
import { ConnectedChoiceField } from '@features/inputs/components/ConnectedChoiceField';
import type { InputConfig } from '@features/inputs/input';
import { APLValue } from '@generated/proto/apl';
import { UUID } from '@generated/proto/common';
import i18n from '@i18n/config';
import type { Player } from '@sim/player/player';
import { randomUUID } from '@sim/utils/misc';
import { Button } from '@ui-kit/Button';
import { Field } from '@ui-kit/Field';
import { Icon } from '@ui-kit/Icon';
import clsx from 'clsx';
import { memo, type ReactNode, useId, useMemo } from 'react';

import { FieldGroup } from '../FieldGroup';

export interface ValuePickerProps {
	player: Player<any>;
	config: InputConfig<Player<any>, APLValue | undefined>;
	/** The trigger's words while the value is empty, in place of "No Condition". */
	placeholder?: string;
	/** A condition: a value that is not yet an `and` or an `or` offers both after it, each adding a second operand to this one. */
	joinable?: boolean;
	/** Drawn after the value's own parts, on its line: an operand list puts its add buttons after its last operand. */
	after?: ReactNode;
	testId?: string;
}

/**
 * The kinds SIML writes as syntax, not by name: `5`, `a > b`, `a + b`, `a and b`, `a or b`, `$name`. Their trigger
 * shows that syntax, which for all but the variable is the caret alone, and the kind's label stays in the menu and
 * names the trigger.
 */
const SIML_SYNTAX: Partial<Record<ValidAPLValueKind, string>> = { const: '', cmp: '', math: '', and: '', or: '', variableRef: '$' };

/**
 * One APL value: a kind, and the fields that kind has.
 *
 * The recursion lives in those fields — a comparison holds two values, an `and` holds a list of
 * them — so this component reaches itself through `FieldGroup` and `AplField`. See `AplField` for
 * why that cycle is safe and what would break it.
 *
 * Nothing here holds a copy of the value: each picker writes its own property of the live message,
 * and the rotation notification is what re-renders.
 */
export const ValuePicker = memo(({ player, config, placeholder, joinable, after, testId }: ValuePickerProps) => {
	const kindId = useId();
	const { isPrepull, isGroup, changeSource, listJoiner: parentJoiner } = useApl();

	const { value, hidden, disabled, frameProps } = useAplInput(player, config);
	const kind = value?.value.oneofKind;

	// A value loaded from a preset or an import may carry no uuid, and the sim keys its per-value
	// validations on one, as `valueListGroup` keys this value's operand list. Minting it is a silent
	// write during render, deliberately without a notification: it changes nothing the user can see,
	// and the list below reads the group in this same render.
	if (value && !value.uuid?.value) value.uuid = UUID.create({ value: randomUUID() });

	// An operand list takes the whole line, so its rows lay out by the row's width, not their own.
	const ownsList = useMemo(() => !!kind && valueKinds[kind].fields.some(field => field.type === 'valueList'), [kind]);

	const choices = useMemo(
		() =>
			pathChoices<APLValueKind>(
				[{ value: undefined, label: i18n.t('rotation_tab.apl.values.none') }, ...valueKindOptions(player, isPrepull, isGroup)],
				Object.is,
			),
		[player, isPrepull, isGroup],
	);

	const kindConfig: InputConfig<Player<any>, APLValueKind> & { id: string } = {
		id: kindId,
		storeSubscribe: changeSource,
		getValue: () => config.getValue(player)?.value.oneofKind,
		setValue: (subject: Player<any>, newKind: APLValueKind) => {
			const source = config.getValue(subject);
			if (source?.value.oneofKind == newKind) return;
			if (newKind) {
				const next = swapValueKind(source, newKind, newKindImpl(valueKinds[newKind], player));
				if (source) source.value = next.value;
				else config.setValue(subject, next);
			} else {
				config.setValue(subject, undefined);
			}
			subject.touchRotation();
		},
	};

	const implConfig = (implKind: ValidAPLValueKind): InputConfig<Player<any>, any> => ({
		// What follows the value, a constant's own caret included, stands right after it, not at the end of its line.
		extraClassNames: joinable || after || implKind === 'const' ? ['ui-apl-snug'] : undefined,
		getValue: () => {
			const source = config.getValue(player);
			return (source && (source.value as any)[implKind]) || valueKinds[implKind].newValue();
		},
		setValue: (subject: Player<any>, newValue: any) => {
			const source = config.getValue(subject);
			if (source) (source.value as any)[implKind] = newValue;
			subject.touchRotation();
		},
	});

	const syntax = kind && SIML_SYNTAX[kind];
	const joiner = kind === 'and' || kind === 'or' ? kind : '';
	// The value becomes the first operand of a new `next` list, and the empty one after it is where to go on. A list is
	// taken whole: `a and b` joined with `or` is `(a and b) or …`.
	const join = (next: Joiner) => {
		const source = config.getValue(player);
		if (!source) return;
		const vals = [APLValue.create({ uuid: { value: randomUUID() }, value: source.value }), APLValue.create({ uuid: { value: randomUUID() } })];
		source.value = next === 'and' ? { oneofKind: 'and', and: { vals } } : { oneofKind: 'or', or: { vals } };
		player.touchRotation();
	};
	const other: Joiner = joiner === 'and' ? 'or' : 'and';

	if (hidden) return null;
	return (
		<Field
			{...frameProps}
			className={['m-0 flex-row items-baseline gap-2', ownsList && 'w-full', ownsList && after && 'flex-wrap', frameProps.className]}
			testId={testId ?? 'apl-value-picker-root'}
			disabled={disabled}>
			<ConnectedChoiceField<Player<any>, APLValueKind>
				modObject={player}
				config={kindConfig}
				options={choices.options}
				optionTree={choices.optionTree}
				variant="link"
				placeholder={placeholder ?? i18n.t('rotation_tab.apl.values.no_condition')}
				// The empty value is an option of the menu, so the caller's words for it are drawn in its place.
				renderValue={syntax !== undefined ? () => syntax : !kind && placeholder ? () => placeholder : undefined}
				ariaLabel={syntax === undefined ? undefined : valueKinds[kind!].label}
				// A typed constant reads first, with the caret that changes its kind after it.
				className={clsx(syntax !== undefined && 'text-muted', syntax === '' && 'ui-apl-kind-caret ui-apl-quiet', kind === 'const' && 'order-last')}
			/>
			{kind && value && (
				<AplProvider
					listGroup={valueListGroup(value)}
					listJoiner={joiner}
					onListJoiner={next => kindConfig.setValue(player, next)}
					onListWrap={joiner && parentJoiner !== other ? () => join(other) : undefined}>
					<FieldGroup key={kind} player={player} config={implConfig(kind)} fields={valueKinds[kind].fields} />
				</AplProvider>
			)}
			{joinable &&
				kind &&
				!joiner &&
				JOINERS.map(next => (
					<Button
						key={next}
						variant="link"
						size="sm"
						className="ui-apl-quiet order-last text-muted"
						disabled={disabled}
						onClick={() => join(next)}
						data-testid="apl-value-join">
						<Icon name="plus" />
						{joinerWord(next)}
					</Button>
				))}
			{/* Under a list this value owns, which takes the line. */}
			{after && <div className={clsx('order-last', ownsList && 'basis-full')}>{after}</div>}
		</Field>
	);
});
