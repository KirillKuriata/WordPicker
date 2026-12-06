import type {
  CardItem,
  CsvDelimiter,
  CsvImportResponse,
  CsvPreviewResponse,
  DeckSummary,
  Rating,
  ReviewResponse,
  StudyQueueResponse,
  User,
  UserStats,
} from './types';

export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, {
      credentials: 'include',
      ...init,
      headers: {
        ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
        ...(init?.headers ?? {}),
      },
    });
  } catch {
    throw new ApiError('Немає з’єднання із сервером. Перевірте мережу та спробуйте знову.', 0);
  }

  let data: unknown = null;
  const contentType = res.headers.get('content-type') || '';
  if (contentType.includes('application/json')) {
    try {
      data = await res.json();
    } catch {
      data = null;
    }
  }

  if (!res.ok) {
    const serverMessage =
      data && typeof data === 'object' && 'error' in data && typeof (data as { error: unknown }).error === 'string'
        ? (data as { error: string }).error
        : data && typeof data === 'object' && 'message' in data && typeof (data as { message: unknown }).message === 'string'
          ? (data as { message: string }).message
          : null;

    throw new ApiError(
      serverMessage ||
        (res.status === 401
          ? 'Сесія завершилася. Увійдіть знову.'
          : res.status >= 500
            ? 'Помилка сервера. Спробуйте трохи пізніше.'
            : 'Не вдалося виконати запит.'),
      res.status
    );
  }

  return data as T;
}

export const api = {
  // Auth
  me: () => request<{ user: User | null }>('/api/auth/me'),

  register: (payload: { email: string; password: string; name?: string }) =>
    request<{ user: User }>('/api/auth/register', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  login: (payload: { email: string; password: string }) =>
    request<{ user: User }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  logout: () =>
    request<{ ok: true }>('/api/auth/logout', {
      method: 'POST',
    }),

  // Stats
  getStats: () => request<UserStats>('/api/stats'),

  // Decks
  getDecks: () => request<{ decks: DeckSummary[] }>('/api/decks'),

  createDeck: (payload: { name: string; description?: string }) =>
    request<{ deck: DeckSummary }>('/api/decks', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  updateDeck: (id: number, payload: { name?: string; description?: string }) =>
    request<{ deck: DeckSummary }>(`/api/decks/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),

  deleteDeck: (id: number) =>
    request<{ ok: true }>(`/api/decks/${id}`, {
      method: 'DELETE',
    }),

  createSampleDeck: () =>
    request<{ deck: DeckSummary }>('/api/decks/sample', {
      method: 'POST',
    }),

  // Cards
  getDeckCards: (deckId: number, q?: string) => {
    const query = q && q.trim() ? `?q=${encodeURIComponent(q.trim())}` : '';
    return request<{ deck: DeckSummary; cards: CardItem[] }>(`/api/decks/${deckId}/cards${query}`);
  },

  createCard: (deckId: number, payload: { front: string; back: string; note?: string }) =>
    request<{ card: CardItem }>(`/api/decks/${deckId}/cards`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  updateCard: (cardId: number, payload: { front?: string; back?: string; note?: string }) =>
    request<{ card: CardItem }>(`/api/cards/${cardId}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),

  deleteCard: (cardId: number) =>
    request<{ ok: true }>(`/api/cards/${cardId}`, {
      method: 'DELETE',
    }),

  // CSV
  previewCsv: (payload: { csvText: string; delimiter?: CsvDelimiter }) =>
    request<CsvPreviewResponse>('/api/import-csv/preview', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  importCsv: (
    deckId: number,
    payload: {
      csvText: string;
      delimiter?: CsvDelimiter;
      hasHeader?: boolean;
      frontCol?: number;
      backCol?: number;
      noteCol?: number | null;
      skipDuplicates?: boolean;
    }
  ) =>
    request<CsvImportResponse>(`/api/decks/${deckId}/import-csv`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),

  getExportCsvUrl: (deckId: number) => `/api/decks/${deckId}/export-csv`,

  // Study
  getStudyCard: (deckId: number) => request<StudyQueueResponse>(`/api/decks/${deckId}/study`),

  reviewCard: (cardId: number, payload: { rating: Rating; durationMs?: number }) =>
    request<ReviewResponse>(`/api/cards/${cardId}/review`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
};
