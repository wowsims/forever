import { Slider as BaseSlider } from '@base-ui/react/slider';
import type { ControlledProps } from '@ui-kit/Field';
import clsx from 'clsx';

export interface SliderProps extends ControlledProps<number> {
	min?: number;
	max?: number;
	step?: number;
	'aria-label': string;
	/** What a screen reader says for the value, which is the number alone without it. */
	valueText?: string;
	className?: string;
	testId?: string;
}

/** A thin track with one thumb. It fills no side, so the words at its ends say what each side means. */
export const Slider = ({
	value,
	onChange,
	disabled,
	min = 0,
	max = 100,
	step = 1,
	'aria-label': ariaLabel,
	valueText,
	className,
	testId = 'slider',
}: SliderProps) => (
	<BaseSlider.Root
		className={clsx('ui-slider', className)}
		value={value}
		min={min}
		max={max}
		step={step}
		disabled={disabled}
		onValueChange={next => onChange(next)}
		data-testid={testId}>
		<BaseSlider.Control className="ui-slider-control">
			<BaseSlider.Track className="ui-slider-track">
				<BaseSlider.Thumb className="ui-slider-thumb" aria-label={ariaLabel} aria-valuetext={valueText} />
			</BaseSlider.Track>
		</BaseSlider.Control>
	</BaseSlider.Root>
);
