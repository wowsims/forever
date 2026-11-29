// Battle.net OAuth and Profile API calls. The token is a client-credentials token, which serves every region.

const TOKEN_URL = 'https://oauth.battle.net/token';
// Renew this long before the token's own expiry, so a request never goes out with one about to lapse.
const TOKEN_EXPIRY_MARGIN_MS = 5 * 60 * 1000;

export class UpstreamError extends Error {
	constructor(
		message: string,
		readonly status: number,
	) {
		super(message);
	}
}

interface Token {
	value: string;
	expiresAt: number;
}

// Shared by every request this isolate serves; it holds no request data, only the app's own token. The
// request is cached, not its result, so the parallel profile calls of one lookup share a single token request.
let cachedToken: Promise<Token> | null = null;

const requestToken = async (env: Env): Promise<Token> => {
	const response = await fetch(TOKEN_URL, {
		method: 'POST',
		headers: {
			Authorization: `Basic ${btoa(`${env.BLIZZARD_CLIENT_ID}:${env.BLIZZARD_CLIENT_SECRET}`)}`,
			'Content-Type': 'application/x-www-form-urlencoded',
		},
		body: 'grant_type=client_credentials',
	});
	if (!response.ok) throw new UpstreamError(`Battle.net token request failed (${response.status})`, response.status);

	const body = await response.json<{ access_token: string; expires_in: number }>();
	return { value: body.access_token, expiresAt: Date.now() + body.expires_in * 1000 - TOKEN_EXPIRY_MARGIN_MS };
};

const getAccessToken = async (env: Env): Promise<string> => {
	const current = cachedToken && (await cachedToken.catch(() => null));
	if (current && current.expiresAt > Date.now()) return current.value;
	cachedToken = requestToken(env);
	return (await cachedToken).value;
};

// A 404 resolves to null: an unknown character's summary, or a profile section the API does not serve for it. Any
// other failure throws.
export const fetchProfile = async <T>(env: Env, region: string, path: string): Promise<T | null> => {
	const token = await getAccessToken(env);
	const url = new URL(path, `https://${region}.api.blizzard.com`);
	url.searchParams.set('namespace', `${env.PROFILE_NAMESPACE_PREFIX}-${region}`);
	url.searchParams.set('locale', 'en_US');

	const response = await fetch(url, { headers: { Authorization: `Bearer ${token}` } });
	// A token revoked before its expiry; the next lookup requests a new one.
	if (response.status == 401) cachedToken = null;
	if (response.status == 404) return null;
	if (!response.ok) throw new UpstreamError(`Profile API ${url.pathname} failed (${response.status})`, response.status);
	return response.json<T>();
};
