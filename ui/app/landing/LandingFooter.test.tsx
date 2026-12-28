import i18n from '@i18n/config';
import { VERSIONS_MANIFEST, withVersionsManifest } from '@testing/versions_manifest';
import { render, screen } from '@testing-library/react';
import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../assets/locales/en/translation.json';
import { LandingFooter } from './LandingFooter';

beforeAll(() => {
	i18n.addResourceBundle('en', 'translation', english, true, true);
});
afterAll(() => {
	i18n.removeResourceBundle('en', 'translation');
});

let restoreFetch = () => {};
afterEach(() => restoreFetch());

const year = new Date().getFullYear();

describe('LandingFooter', () => {
	it('renders nothing when the manifest cannot be fetched', async () => {
		restoreFetch = withVersionsManifest(new Error('offline'));
		const { container } = render(<LandingFooter />);
		await new Promise(resolve => setTimeout(resolve, 0));
		expect(container.childElementCount).toBe(0);
	});

	it('renders nothing for a manifest schema it does not know', async () => {
		restoreFetch = withVersionsManifest({ ...VERSIONS_MANIFEST, schemaVersion: 2 });
		const { container } = render(<LandingFooter />);
		await new Promise(resolve => setTimeout(resolve, 0));
		expect(container.childElementCount).toBe(0);
	});

	it('shows the versions, communities and legal line from the manifest', async () => {
		restoreFetch = withVersionsManifest(VERSIONS_MANIFEST);
		render(<LandingFooter />);
		const realm = await screen.findByRole('link', { name: 'Example Realm' });
		expect(realm.getAttribute('href')).toBe('https://discord.gg/example');
		expect(realm.getAttribute('target')).toBe('_blank');
		expect(screen.getByRole('navigation', { name: 'Partner Servers' })).toBeTruthy();
		expect(screen.getByRole('contentinfo').textContent).toContain(`© 2020-${year} WoWSims contributors`);
	});

	it('links live versions in the same tab and leaves a wip version unlinked', async () => {
		restoreFetch = withVersionsManifest(VERSIONS_MANIFEST);
		render(<LandingFooter />);
		await screen.findByRole('link', { name: 'Example Realm' });
		const mop = screen.getByRole('link', { name: 'Mists of Pandaria' });
		expect(mop.getAttribute('href')).toBe('https://www.wowsims.com/mop/');
		expect(mop.getAttribute('target')).toBeNull();
		expect(screen.getByText('Next Expansion').closest('a')).toBeNull();
	});
});
