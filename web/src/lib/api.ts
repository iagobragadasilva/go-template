// The one place the page talks to the Go API. Every call goes through
// request(), so errors arrive in one shape everywhere.

export class ApiError extends Error {
	constructor(
		readonly status: number,
		readonly code: string,
		message: string
	) {
		super(message);
	}
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
	let res: Response;
	try {
		res = await fetch('/api/v1' + path, {
			method,
			headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
			body: body === undefined ? undefined : JSON.stringify(body)
		});
	} catch {
		// fetch only throws when no answer came back at all.
		throw new ApiError(
			0,
			'network',
			'Could not reach the server. Check that it is running, then try again.'
		);
	}
	if (res.status === 204) return undefined as T;
	const data = (await res.json().catch(() => null)) as unknown;
	if (!res.ok) {
		const failure = (data as { error?: { code?: string; message?: string } } | null)?.error;
		throw new ApiError(res.status, failure?.code ?? 'unknown', failure?.message ?? res.statusText);
	}
	return data as T;
}

export type Health = { status: string; version: string };
export type Note = { id: number; text: string; created_at: string };

export const api = {
	health: () => request<Health>('GET', '/health'),
	notes: {
		list: () => request<Note[]>('GET', '/notes'),
		create: (text: string) => request<Note>('POST', '/notes', { text }),
		remove: (id: number) => request<void>('DELETE', `/notes/${id}`)
	}
};
