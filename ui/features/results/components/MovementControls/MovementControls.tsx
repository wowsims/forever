import i18n from '@i18n/config';
import { formatDurationSeconds } from '@sim/utils/format';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { ToggleGroup } from '@ui-kit/ToggleGroup';

import { type Playback, PLAYBACK_SPEEDS } from '../../hooks/usePlayback';
import { momentAt, type MovementRun, playerTargetAt, rangeZone, targetLaneAt, walkingAt, yardsAt } from '../../model/movement/movement';

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(`results_tab.details.movement.${key}`, options);

export interface MovementControlsProps {
	run: MovementRun;
	playback: Playback;
	/** In a column beside the map, with each reading under its own label, in place of one line under the map. */
	stacked?: boolean;
}

/** Play, pause and the speed, and what the player does at the playback's time. */
export const MovementControls = ({ run, playback: { time, playing, toggle, speed, setSpeed }, stacked = false }: MovementControlsProps) => {
	const moment = momentAt(run, time);
	const target = targetLaneAt(run, moment);
	const yards = yardsAt(run, moment, target)[0];
	const zone = rangeZone(yards, run.deadZone);
	const targetLabel = target && walkingAt(target, moment) ? t('unit_moving', { unit: target.name }) : target?.name;
	const attacking = !!target && target.index === playerTargetAt(run, moment);
	const moving = walkingAt(run, moment);

	const play = (
		<Button variant={stacked ? 'primary' : 'outline-primary'} size={stacked ? 'sm' : 'xs'} aria-label={playing ? t('pause') : t('play')} onClick={toggle}>
			<Icon name={playing ? 'pause' : 'play'} fixedWidth />
		</Button>
	);
	const speeds = (
		<ToggleGroup
			size="xs"
			aria-label={t('speed_label')}
			value={speed}
			onChange={setSpeed}
			options={PLAYBACK_SPEEDS.map(value => ({ value, label: t('speed', { speed: value }) }))}
		/>
	);

	if (stacked) {
		const zoneLabel = t(`zones.${zone}`);
		const clock = formatDurationSeconds(time, { separatorStyle: 'colon', minimumUnit: 'minutes', showMilliseconds: true });
		const readings = [
			{ id: 'attacking', value: attacking ? targetLabel : t('readings.nobody') },
			{ id: 'distance', value: t('readings.yards', { yards: yards.toFixed(1) }) },
			{ id: 'reach', value: moving ? t('unit_moving', { unit: zoneLabel }) : zoneLabel },
		];
		return (
			<div className="flex flex-col gap-2">
				<div className="flex items-center gap-2">
					{play}
					<span className="text-xl leading-none font-bold tabular-nums">{clock}</span>
				</div>
				{speeds}
				<dl className="m-0 flex flex-col gap-2 tabular-nums">
					{readings.map(({ id, value }) => (
						<div key={id}>
							<dt className="text-xs font-normal text-foreground-disabled">{t(`readings.${id}`)}</dt>
							<dd data-zone={id === 'reach' ? zone : undefined} className="m-0 data-[zone=dead_zone]:text-danger">
								{value}
							</dd>
						</div>
					))}
				</dl>
			</div>
		);
	}

	return (
		<div className="flex flex-wrap items-center gap-2">
			{play}
			{speeds}
			<p className="ml-2 flex flex-wrap items-center gap-x-4 tabular-nums">
				<span>{t('time', { time: time.toFixed(2) })}</span>
				<span>{t('unit', { name: run.tracks[0].name, yards: yards.toFixed(2) })}</span>
				<span data-zone={zone} className="data-[zone=dead_zone]:text-danger">
					{t(`zones.${zone}`)}
				</span>
				{moving && <span>{t('moving')}</span>}
				<span>{attacking ? t('target', { name: targetLabel }) : t('no_target')}</span>
			</p>
		</div>
	);
};
