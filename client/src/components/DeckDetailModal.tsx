import { useCallback, useEffect, useState, type FormEvent } from 'react';
import {
  Check,
  Download,
  FileSpreadsheet,
  Loader2,
  Pencil,
  Plus,
  Search,
  Trash2,
  X,
} from 'lucide-react';
import { api, ApiError } from '../api';
import type { CardItem, DeckSummary } from '../types';
import { formatCardCount, formatDueShort } from '../utils/format';

interface DeckDetailModalProps {
  deck: DeckSummary;
  onClose: () => void;
  onOpenCsvImport: (deckId: number) => void;
  onDeckDeleted: (deckId: number) => Promise<void>;
  onDataChanged: () => Promise<void>;
}

export function DeckDetailModal({
  deck: initialDeck,
  onClose,
  onOpenCsvImport,
  onDeckDeleted,
  onDataChanged,
}: DeckDetailModalProps) {
  const [deck, setDeck] = useState<DeckSummary>(initialDeck);
  const [cards, setCards] = useState<CardItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [searchQuery, setSearchQuery] = useState('');

  // Add card form
  const [showAddForm, setShowAddForm] = useState(false);
  const [addFront, setAddFront] = useState('');
  const [addBack, setAddBack] = useState('');
  const [addNote, setAddNote] = useState('');
  const [addingCard, setAddingCard] = useState(false);

  // Edit deck metadata
  const [editingDeck, setEditingDeck] = useState(false);
  const [deckName, setDeckName] = useState(initialDeck.name);
  const [deckDesc, setDeckDesc] = useState(initialDeck.description);
  const [savingDeck, setSavingDeck] = useState(false);

  // Delete deck confirmation
  const [confirmDeleteDeck, setConfirmDeleteDeck] = useState(false);
  const [deletingDeck, setDeletingDeck] = useState(false);

  // Inline card edit
  const [editingCardId, setEditingCardId] = useState<number | null>(null);
  const [editFront, setEditFront] = useState('');
  const [editBack, setEditBack] = useState('');
  const [editNote, setEditNote] = useState('');
  const [savingCardId, setSavingCardId] = useState<number | null>(null);
  const [deletingCardId, setDeletingCardId] = useState<number | null>(null);

  const fetchCards = useCallback(
    async (q?: string) => {
      setError(null);
      try {
        const res = await api.getDeckCards(initialDeck.id, q);
        setDeck(res.deck);
        setCards(res.cards);
      } catch (err) {
        setError(err instanceof ApiError ? err.message : 'Не удалось загрузить карточки.');
      } finally {
        setLoading(false);
      }
    },
    [initialDeck.id]
  );

  // Debounced search fetch
  useEffect(() => {
    const timer = window.setTimeout(() => {
      void fetchCards(searchQuery);
    }, searchQuery ? 220 : 0);
    return () => window.clearTimeout(timer);
  }, [fetchCards, searchQuery]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  const handleSaveDeck = async (e: FormEvent) => {
    e.preventDefault();
    const trimmed = deckName.trim();
    if (!trimmed) {
      setError('Название стопки не может быть пустым.');
      return;
    }
    setSavingDeck(true);
    setError(null);
    try {
      const res = await api.updateDeck(deck.id, {
        name: trimmed,
        description: deckDesc.trim(),
      });
      setDeck(res.deck);
      setEditingDeck(false);
      await onDataChanged();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Не удалось обновить стопку.');
    } finally {
      setSavingDeck(false);
    }
  };

  const handleDeleteDeck = async () => {
    setDeletingDeck(true);
    setError(null);
    try {
      await api.deleteDeck(deck.id);
      await onDeckDeleted(deck.id);
      onClose();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Не удалось удалить стопку.');
      setDeletingDeck(false);
    }
  };

  const handleAddCard = async (e: FormEvent) => {
    e.preventDefault();
    if (!addFront.trim() || !addBack.trim()) {
      setError('Заполните лицевую и обратную стороны карточки.');
      return;
    }
    setAddingCard(true);
    setError(null);
    try {
      await api.createCard(deck.id, {
        front: addFront.trim(),
        back: addBack.trim(),
        note: addNote.trim() || undefined,
      });
      setAddFront('');
      setAddBack('');
      setAddNote('');
      await fetchCards(searchQuery);
      await onDataChanged();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Не удалось добавить карточку.');
    } finally {
      setAddingCard(false);
    }
  };

  const startEditCard = (card: CardItem) => {
    setEditingCardId(card.id);
    setEditFront(card.front);
    setEditBack(card.back);
    setEditNote(card.note);
    setError(null);
  };

  const handleSaveCard = async (cardId: number) => {
    if (!editFront.trim() || !editBack.trim()) {
      setError('Лицевая и обратная стороны не могут быть пустыми.');
      return;
    }
    setSavingCardId(cardId);
    setError(null);
    try {
      const res = await api.updateCard(cardId, {
        front: editFront.trim(),
        back: editBack.trim(),
        note: editNote.trim(),
      });
      setCards((prev) => prev.map((c) => (c.id === cardId ? res.card : c)));
      setEditingCardId(null);
      await onDataChanged();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Не удалось сохранить изменения.');
    } finally {
      setSavingCardId(null);
    }
  };

  const handleDeleteCard = async (cardId: number) => {
    setDeletingCardId(cardId);
    setError(null);
    try {
      await api.deleteCard(cardId);
      setCards((prev) => prev.filter((c) => c.id !== cardId));
      setDeck((d) => ({ ...d, totalCards: Math.max(0, d.totalCards - 1) }));
      await onDataChanged();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Не удалось удалить карточку.');
    } finally {
      setDeletingCardId(null);
    }
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center p-0 sm:items-center sm:p-4"
      style={{ backgroundColor: 'rgba(17, 17, 19, 0.52)', backdropFilter: 'blur(4px)' }}
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
      role="dialog"
      aria-modal="true"
      aria-labelledby="deck-detail-title"
    >
      <div
        className="animate-fade-up flex max-h-[92dvh] w-full max-w-2xl flex-col overflow-hidden rounded-t-3xl sm:rounded-2xl"
        style={{
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-subtle)',
          boxShadow: 'var(--shadow-modal)',
        }}
      >
        {/* Top Header */}
        <div
          className="flex shrink-0 items-start justify-between gap-3 px-5 py-4 sm:px-6"
          style={{ borderBottom: '1px solid var(--border-subtle)' }}
        >
          <div className="min-w-0 flex-1">
            <div className="flex items-center gap-2">
              <h2
                id="deck-detail-title"
                className="truncate text-lg font-semibold tracking-[-0.02em]"
                style={{ color: 'var(--ink-primary)' }}
              >
                {deck.name}
              </h2>
              <button
                type="button"
                onClick={() => {
                  setEditingDeck((v) => !v);
                  setDeckName(deck.name);
                  setDeckDesc(deck.description);
                }}
                className="wp-btn-icon min-h-[34px] min-w-[34px]"
                aria-label="Переименовать стопку"
                title="Редактировать стопку"
              >
                <Pencil className="h-3.5 w-3.5" strokeWidth={1.75} />
              </button>
            </div>
            <p className="mt-0.5 text-xs" style={{ color: 'var(--ink-muted)' }}>
              {formatCardCount(deck.totalCards)}
              {deck.description ? ` · ${deck.description}` : ''}
            </p>
          </div>
          <button type="button" onClick={onClose} className="wp-btn-icon -mr-1" aria-label="Закрыть">
            <X className="h-5 w-5" strokeWidth={1.75} />
          </button>
        </div>

        {/* Scrollable Content */}
        <div className="flex-1 overflow-y-auto px-5 py-4 pb-safe-4 space-y-4 sm:px-6 sm:pb-6">
          {/* Edit Deck Metadata Panel */}
          {editingDeck && (
            <form
              onSubmit={handleSaveDeck}
              className="animate-fade-up rounded-2xl p-4 space-y-3"
              style={{
                backgroundColor: 'var(--bg-surface-subtle)',
                border: '1px solid var(--border-subtle)',
              }}
            >
              <div className="grid gap-3 sm:grid-cols-2">
                <div>
                  <label className="mb-1 block text-xs font-medium" style={{ color: 'var(--ink-secondary)' }}>
                    Название стопки
                  </label>
                  <input
                    type="text"
                    value={deckName}
                    onChange={(e) => setDeckName(e.target.value)}
                    className="wp-input"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-medium" style={{ color: 'var(--ink-secondary)' }}>
                    Описание
                  </label>
                  <input
                    type="text"
                    value={deckDesc}
                    onChange={(e) => setDeckDesc(e.target.value)}
                    placeholder="Необязательно"
                    className="wp-input"
                  />
                </div>
              </div>
              <div className="flex justify-end gap-2">
                <button
                  type="button"
                  onClick={() => setEditingDeck(false)}
                  className="wp-btn-secondary min-h-[40px] text-xs"
                >
                  Отмена
                </button>
                <button
                  type="submit"
                  disabled={savingDeck}
                  className="wp-btn-primary min-h-[40px] text-xs"
                >
                  {savingDeck && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                  <span>Сохранить</span>
                </button>
              </div>
            </form>
          )}

          {/* Action Toolbar */}
          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() => setShowAddForm((v) => !v)}
              className="wp-btn-primary min-h-[40px] px-3.5 text-xs"
            >
              <Plus className="h-4 w-4" strokeWidth={2} />
              <span>Добавить карточку</span>
            </button>

            <button
              type="button"
              onClick={() => {
                onClose();
                onOpenCsvImport(deck.id);
              }}
              className="wp-btn-secondary min-h-[40px] px-3 text-xs"
            >
              <FileSpreadsheet className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Импорт CSV</span>
            </button>

            <a
              href={api.getExportCsvUrl(deck.id)}
              download
              className="wp-btn-secondary min-h-[40px] px-3 text-xs no-underline"
            >
              <Download className="h-3.5 w-3.5" strokeWidth={1.75} />
              <span>Экспорт CSV</span>
            </a>

            <div className="ml-auto">
              {!confirmDeleteDeck ? (
                <button
                  type="button"
                  onClick={() => setConfirmDeleteDeck(true)}
                  className="wp-btn-icon px-2.5 gap-1.5 text-xs"
                  style={{ color: 'var(--rate-1-ink)' }}
                  aria-label="Удалить стопку"
                >
                  <Trash2 className="h-4 w-4" strokeWidth={1.75} />
                  <span className="hidden sm:inline">Удалить стопку</span>
                </button>
              ) : (
                <div className="flex items-center gap-1.5">
                  <button
                    type="button"
                    disabled={deletingDeck}
                    onClick={handleDeleteDeck}
                    className="wp-rate-1 inline-flex min-h-[38px] items-center gap-1.5 rounded-xl px-3 text-xs font-medium cursor-pointer"
                  >
                    {deletingDeck && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                    <span>Удалить навсегда</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => setConfirmDeleteDeck(false)}
                    className="wp-btn-secondary min-h-[38px] px-2.5 text-xs"
                  >
                    Отмена
                  </button>
                </div>
              )}
            </div>
          </div>

          {/* Add Single Card Form */}
          {showAddForm && (
            <form
              onSubmit={handleAddCard}
              className="animate-fade-up rounded-2xl p-4 space-y-3"
              style={{
                backgroundColor: 'var(--bg-surface-subtle)',
                border: '1px solid var(--border-subtle)',
              }}
            >
              <div className="grid gap-3 sm:grid-cols-2">
                <div>
                  <label className="mb-1 block text-xs font-medium" style={{ color: 'var(--ink-secondary)' }}>
                    Лицевая сторона
                  </label>
                  <textarea
                    rows={2}
                    autoFocus
                    value={addFront}
                    onChange={(e) => setAddFront(e.target.value)}
                    placeholder="Слово, фраза или вопрос"
                    className="wp-input resize-none"
                  />
                </div>
                <div>
                  <label className="mb-1 block text-xs font-medium" style={{ color: 'var(--ink-secondary)' }}>
                    Обратная сторона
                  </label>
                  <textarea
                    rows={2}
                    value={addBack}
                    onChange={(e) => setAddBack(e.target.value)}
                    placeholder="Перевод или ответ"
                    className="wp-input resize-none"
                  />
                </div>
              </div>
              <div>
                <label className="mb-1 block text-xs font-medium" style={{ color: 'var(--ink-secondary)' }}>
                  Заметка / пример <span style={{ color: 'var(--ink-muted)' }}>(необязательно)</span>
                </label>
                <input
                  type="text"
                  value={addNote}
                  onChange={(e) => setAddNote(e.target.value)}
                  placeholder="Контекст или предложение с этим словом"
                  className="wp-input"
                />
              </div>
              <div className="flex justify-end gap-2">
                <button
                  type="button"
                  onClick={() => setShowAddForm(false)}
                  className="wp-btn-secondary min-h-[40px] text-xs"
                >
                  Закрыть
                </button>
                <button
                  type="submit"
                  disabled={addingCard}
                  className="wp-btn-primary min-h-[40px] text-xs"
                >
                  {addingCard && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                  <span>Добавить</span>
                </button>
              </div>
            </form>
          )}

          {/* Search */}
          <div className="relative">
            <Search
              className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2"
              style={{ color: 'var(--ink-muted)' }}
              strokeWidth={1.75}
            />
            <input
              type="search"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Поиск по карточкам…"
              className="wp-input pl-10"
            />
          </div>

          {error && (
            <div
              role="alert"
              className="rounded-xl px-3.5 py-2.5 text-xs"
              style={{
                backgroundColor: 'var(--rate-1-bg)',
                border: '1px solid var(--rate-1-border)',
                color: 'var(--rate-1-ink)',
              }}
            >
              {error}
            </div>
          )}

          {/* Card List */}
          {loading ? (
            <div className="flex justify-center py-10">
              <Loader2 className="h-5 w-5 animate-spin" style={{ color: 'var(--ink-muted)' }} />
            </div>
          ) : cards.length === 0 ? (
            <div
              className="rounded-2xl py-10 text-center text-sm"
              style={{
                backgroundColor: 'var(--bg-surface-subtle)',
                border: '1px solid var(--border-subtle)',
                color: 'var(--ink-muted)',
              }}
            >
              {searchQuery.trim()
                ? 'По этому запросу карточек не найдено.'
                : 'В этой стопке пока нет карточек.'}
            </div>
          ) : (
            <div className="space-y-2">
              {cards.map((card) => {
                const isEditing = editingCardId === card.id;

                if (isEditing) {
                  return (
                    <div
                      key={card.id}
                      className="rounded-2xl p-3.5 space-y-2.5"
                      style={{
                        backgroundColor: 'var(--bg-surface-subtle)',
                        border: '1px solid var(--border-strong)',
                      }}
                    >
                      <div className="grid gap-2.5 sm:grid-cols-2">
                        <input
                          type="text"
                          value={editFront}
                          onChange={(e) => setEditFront(e.target.value)}
                          placeholder="Лицевая сторона"
                          className="wp-input"
                        />
                        <input
                          type="text"
                          value={editBack}
                          onChange={(e) => setEditBack(e.target.value)}
                          placeholder="Обратная сторона"
                          className="wp-input"
                        />
                      </div>
                      <input
                        type="text"
                        value={editNote}
                        onChange={(e) => setEditNote(e.target.value)}
                        placeholder="Заметка (необязательно)"
                        className="wp-input"
                      />
                      <div className="flex justify-end gap-2">
                        <button
                          type="button"
                          onClick={() => setEditingCardId(null)}
                          className="wp-btn-secondary min-h-[38px] px-3 text-xs"
                        >
                          Отмена
                        </button>
                        <button
                          type="button"
                          disabled={savingCardId === card.id}
                          onClick={() => handleSaveCard(card.id)}
                          className="wp-btn-primary min-h-[38px] px-3 text-xs"
                        >
                          {savingCardId === card.id ? (
                            <Loader2 className="h-3.5 w-3.5 animate-spin" />
                          ) : (
                            <Check className="h-3.5 w-3.5" />
                          )}
                          <span>Сохранить</span>
                        </button>
                      </div>
                    </div>
                  );
                }

                return (
                  <div
                    key={card.id}
                    className="flex items-start justify-between gap-3 rounded-2xl px-4 py-3 transition-colors"
                    style={{
                      backgroundColor: 'var(--bg-surface-subtle)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5">
                        <span
                          className="text-sm font-medium break-words"
                          style={{ color: 'var(--ink-primary)' }}
                        >
                          {card.front}
                        </span>
                        <span className="text-xs" style={{ color: 'var(--ink-muted)' }}>
                          —
                        </span>
                        <span
                          className="text-sm break-words"
                          style={{ color: 'var(--ink-secondary)' }}
                        >
                          {card.back}
                        </span>
                      </div>

                      {card.note && (
                        <p className="mt-1 text-xs break-words" style={{ color: 'var(--ink-muted)' }}>
                          {card.note}
                        </p>
                      )}

                      <div className="mt-1.5 flex flex-wrap items-center gap-2 text-[11px]" style={{ color: 'var(--ink-muted)' }}>
                        <span>{formatDueShort(card.dueAt, card.state)}</span>
                        {card.reps > 0 && (
                          <>
                            <span>·</span>
                            <span>Повторений: {card.reps}</span>
                          </>
                        )}
                      </div>
                    </div>

                    <div className="flex shrink-0 items-center gap-0.5">
                      <button
                        type="button"
                        onClick={() => startEditCard(card)}
                        className="wp-btn-icon min-h-[40px] min-w-[40px]"
                        aria-label="Редактировать карточку"
                      >
                        <Pencil className="h-4 w-4" strokeWidth={1.75} />
                      </button>
                      <button
                        type="button"
                        disabled={deletingCardId === card.id}
                        onClick={() => handleDeleteCard(card.id)}
                        className="wp-btn-icon min-h-[40px] min-w-[40px]"
                        aria-label="Удалить карточку"
                      >
                        {deletingCardId === card.id ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Trash2 className="h-4 w-4" strokeWidth={1.75} />
                        )}
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
