import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { ToggleGroup } from '@ui-kit/ToggleGroup';

import { type Playback, PLAYBACK_SPEEDS } from '../../hooks/usePlayback';
import { momentAt, type MovementRun, playerTargetAt, rangeZone, targetLaneAt, walkingAt, yardsAt } from '../../model/movement/movement';

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(`results_tab.details.movement.${key}`, options);

export interface MovementControlsProps {
	run: MovementRun;
	playback: Playback;
}

/** Play, pause and the speed, and what the player does at the playback's time. */
export const MovementControls = ({ run, playback: { time, playing, toggle, speed, setSpeed } }: MovementControlsProps) => {
	const moment = momentAt(run, time);
	const target = targetLaneAt(run, moment);
	const yards = yardsAt(run, moment, target)[0];
	const zone = rangeZone(yards, run.deadZone);
	const targetLabel = target && walkingAt(target, moment) ? t('unit_moving', { unit: target.name }) : target?.name;

	return (
		<div className="flex flex-wrap items-center gap-2">
			<Button variant="outline-primary" size="xs" aria-label={playing ? t('pause') : t('play')} onClick={toggle}>
				<Icon name={playing ? 'pause' : 'play'} fixedWidth />
			</Button>
			<ToggleGroup
				size="xs"
				aria-label={t('speed_label')}
				value={speed}
				onChange={setSpeed}
				options={PLAYBACK_SPEEDS.map(value => ({ value, label: t('speed', { speed: value }) }))}
			/>
			<p className="ml-2 flex flex-wrap items-center gap-x-4 tabular-nums">
				<span>{t('time', { time: time.toFixed(2) })}</span>
				<span>{t('unit', { name: run.tracks[0].name, yards: yards.toFixed(2) })}</span>
				<span data-zone={zone} className="data-[zone=dead_zone]:text-danger">
					{t(`zones.${zone}`)}
				</span>
				{walkingAt(run, moment) && <span>{t('moving')}</span>}
				<span>{target && target.index === playerTargetAt(run, moment) ? t('target', { name: targetLabel }) : t('no_target')}</span>
			</p>
		</div>
	);
};
