import { Slider as BaseSlider } from '@base-ui/react/slider';
import type { ControlledProps } from '@ui-kit/Field';

export interface SliderProps extends ControlledProps<number> {
	/** The value a drag ends on, or a key sets. `onChange` also reports every step on the way. */
	onCommit?: (value: number) => void;
	step?: number;
	'aria-label': string;
	/** What a screen reader says for the value, which is the number alone without it. */
	valueText?: string;
	testId?: string;
}

// From the line's own top edge to its middle. Base UI's `top: 50%` starts half a pixel under that edge, which the browser
// rounds apart from the line, so the thumb would sit half a pixel off it.
const THUMB_ON_LINE = { top: 0, translate: '-50% calc(-50% + 0.5px)' };

/** A thin track from 0 to 100 with one thumb. It fills no side, so the words at its ends say what each side means. */
export const Slider = ({ value, onChange, onCommit, disabled, step = 1, 'aria-label': ariaLabel, valueText, testId = 'slider' }: SliderProps) => (
	<BaseSlider.Root
		className="ui-slider"
		value={value}
		step={step}
		disabled={disabled}
		onValueChange={next => onChange(next)}
		onValueCommitted={next => onCommit?.(next)}
		data-testid={testId}>
		<BaseSlider.Control className="ui-slider-control">
			<BaseSlider.Track className="ui-slider-track">
				<BaseSlider.Thumb className="ui-slider-thumb" style={THUMB_ON_LINE} aria-label={ariaLabel} aria-valuetext={valueText} />
			</BaseSlider.Track>
		</BaseSlider.Control>
	</BaseSlider.Root>
);
