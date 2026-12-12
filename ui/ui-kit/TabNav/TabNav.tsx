import { Tabs } from '@base-ui/react/tabs';
import { TabBadge } from '@ui-kit/TabBadge';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import { type ReactNode, useId } from 'react';

export interface TabNavTab {
	id: string;
	label: ReactNode;
	className?: string;
	badge?: string;
	tabId?: string;
	ariaControls?: string;
	dataLabel?: string;
	buttonClassName?: string;
	/** Shown on hover in the `sim` variant, on the side of the tab away from the page edge. */
	tooltip?: string;
}

export interface TabNavProps {
	tabs: Array<TabNavTab>;
	className?: string;
	variant?: 'nav-tabs' | 'sim';
	/** The `sim` variant's edge of the page: `bottom` spreads the tabs across the bar and marks the open one with a thicker underline. */
	placement?: 'top' | 'bottom';
	tabItemClassName?: string;
	bordered?: boolean;
	/** From `lg` up. Below it the tabs stay on one row and scroll sideways. */
	wrap?: boolean;
	testId?: string;
}

export const TabNav = ({ tabs, className, variant = 'nav-tabs', placement = 'top', tabItemClassName, bordered = true, wrap = true, testId }: TabNavProps) => {
	const tooltipId = useId();
	if (variant === 'sim') {
		return (
			<>
				<Tabs.List className={clsx('ui-tabs-sim font-bold', className)} data-testid={testId} data-placement={placement} activateOnFocus>
					{tabs.map(tab => (
						<Tabs.Tab
							key={tab.id}
							value={tab.id}
							className={clsx(tab.id, 'ui-tab', tab.buttonClassName)}
							data-testid={tab.id}
							{...tooltipAnchorProps(tab.tooltip === undefined ? undefined : tooltipId, tab.tooltip)}>
							{tab.label}
							<TabBadge label={tab.badge} />
						</Tabs.Tab>
					))}
				</Tabs.List>
				{tabs.some(tab => tab.tooltip !== undefined) && <Tooltip id={tooltipId} place={placement === 'bottom' ? 'top' : 'bottom'} />}
			</>
		);
	}

	return (
		<Tabs.List
			className={clsx('ui-tabs', wrap ? 'flex-wrap max-lg:flex-nowrap' : 'flex-nowrap', bordered ? 'border-b border-b-border' : 'border-b-0', className)}
			data-testid={testId}
			activateOnFocus
			render={<ul />}>
			{tabs.map(tab => (
				<li key={tab.id} className={clsx('flex items-center', tabItemClassName, tab.className)} role="presentation">
					<Tabs.Tab
						value={tab.id}
						id={tab.tabId}
						aria-controls={tab.ariaControls ?? tab.id}
						data-label={tab.dataLabel}
						className={clsx('ui-tab ui-tab-nav', tab.buttonClassName)}>
						{tab.label}
						<TabBadge label={tab.badge} />
					</Tabs.Tab>
				</li>
			))}
		</Tabs.List>
	);
};
