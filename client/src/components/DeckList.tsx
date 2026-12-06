import { useState, type FormEvent } from 'react';
import {
  ArrowRight,
  FileSpreadsheet,
  Layers,
  Loader2,
  Plus,
  SlidersHorizontal,
  Sparkles,
  X,
} from 'lucide-react';
import { api, ApiError } from '../api';
import type { DeckSummary, UserStats } from '../types';
import { formatCardCount } from '../utils/format';

interface DeckListProps {
  decks: DeckSummary[];
  stats: UserStats | null;
  loading: boolean;
  onSelectStudy: (deck: DeckSummary) => void;
  onOpenDetail: (deck: DeckSummary) => void;
  onOpenCsvImport: (deckId?: number | null) => void;
  onRefresh: () => Promise<void>;
}

export function DeckList({
  decks,
  stats,
  loading,
  onSelectStudy,
  onOpenDetail,
  onOpenCsvImport,
  onRefresh,
}: DeckListProps) {
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [newName, setNewName] = useState('');
  const [newDesc, setNewDesc] = useState('');
  const [createError, setCreateError] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [loadingSample, setLoadingSample] = useState(false);
  const [sampleError, setSampleError] = useState<string | null>(null);

  const handleCreateDeck = async (e: FormEvent) => {
    e.preventDefault();
    const trimmedName = newName.trim();
    if (!trimmedName) {
      setCreateError('Введіть назву колоди.');
      return;
    }

    setCreateError(null);
    setCreating(true);
    try {
      await api.createDeck({
        name: trimmedName,
        description: newDesc.trim() || undefined,
      });
      setNewName('');
      setNewDesc('');
      setShowCreateForm(false);
      await onRefresh();
    } catch (err) {
      setCreateError(err instanceof ApiError ? err.message : 'Не вдалося створити колоду.');
    } finally {
      setCreating(false);
    }
  };

  const handleLoadSample = async () => {
    setSampleError(null);
    setLoadingSample(true);
    try {
      await api.createSampleDeck();
      await onRefresh();
    } catch (err) {
      setSampleError(err instanceof ApiError ? err.message : 'Не вдалося завантажити приклад колоди.');
    } finally {
      setLoadingSample(false);
    }
  };

  return (
    <main className="mx-auto w-full max-w-3xl flex-1 px-4 pt-6 pb-10 pb-safe-4 sm:px-6 sm:pt-8">
      {/* Compact Stats Strip */}
      <section aria-label="Статистика" className="mb-7">
        <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4 sm:gap-3">
          {[
            {
              label: 'Сьогодні пройдено',
              value: stats ? String(stats.reviewedToday) : '—',
              sub:
                stats && stats.retentionRateToday !== null
                  ? `точність ${Math.round(stats.retentionRateToday)}%`
                  : null,
            },
            {
              label: 'До повторення',
              value: stats ? String(stats.totalDue) : '—',
              sub: stats ? `усього ${stats.totalCards}` : null,
            },
            {
              label: 'Засвоєно',
              value: stats ? String(stats.masteredCards) : '—',
              sub:
                stats && stats.totalCards > 0
                  ? `${Math.round((stats.masteredCards / stats.totalCards) * 100)}%`
                  : null,
            },
            {
              label: 'Серія (днів)',
              value: stats ? String(stats.streakDays) : '—',
              sub: stats && stats.streakDays > 0 ? 'поспіль' : null,
            },
          ].map((stat) => (
            <div
              key={stat.label}
              className="wp-surface rounded-2xl px-4 py-3.5"
            >
              <div className="text-[11px] font-medium" style={{ color: 'var(--ink-muted)' }}>
                {stat.label}
              </div>
              <div className="mt-1 flex items-baseline gap-2">
                <span
                  className="text-2xl font-semibold tabular-nums tracking-[-0.03em]"
                  style={{ color: 'var(--ink-primary)' }}
                >
                  {stat.value}
                </span>
                {stat.sub && (
                  <span className="truncate text-[11px]" style={{ color: 'var(--ink-muted)' }}>
                    {stat.sub}
                  </span>
                )}
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Section Header & Actions */}
      <section className="mb-5 flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1
            className="text-xl font-semibold tracking-[-0.025em]"
            style={{ color: 'var(--ink-primary)' }}
          >
            Колоди карток
          </h1>
          <p className="mt-0.5 text-xs" style={{ color: 'var(--ink-muted)' }}>
            {decks.length > 0
              ? 'Оберіть колоду, щоб почати повторення'
              : 'Створіть колоду вручну або завантажте слова з CSV'}
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => onOpenCsvImport(null)}
            className="wp-btn-secondary text-sm"
          >
            <FileSpreadsheet className="h-4 w-4" strokeWidth={1.75} />
            <span>Імпорт CSV</span>
          </button>
          <button
            type="button"
            onClick={() => {
              setShowCreateForm((v) => !v);
              setCreateError(null);
            }}
            className="wp-btn-primary text-sm"
          >
            <Plus className="h-4 w-4" strokeWidth={2} />
            <span>Нова колода</span>
          </button>
        </div>
      </section>

      {/* Inline Create Deck Form */}
      {showCreateForm && (
        <form
          onSubmit={handleCreateDeck}
          className="animate-fade-up wp-elevated mb-5 rounded-2xl p-5"
        >
          <div className="mb-4 flex items-center justify-between">
            <h2 className="text-sm font-semibold" style={{ color: 'var(--ink-primary)' }}>
              Нова колода
            </h2>
            <button
              type="button"
              onClick={() => setShowCreateForm(false)}
              className="wp-btn-icon -mr-2"
              aria-label="Закрити форму"
            >
              <X className="h-4 w-4" />
            </button>
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div>
              <label
                htmlFor="new-deck-name"
                className="mb-1.5 block text-xs font-medium"
                style={{ color: 'var(--ink-secondary)' }}
              >
                Назва
              </label>
              <input
                id="new-deck-name"
                type="text"
                autoFocus
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                placeholder="Наприклад, Англійська B2"
                className="wp-input"
              />
            </div>

            <div>
              <label
                htmlFor="new-deck-desc"
                className="mb-1.5 block text-xs font-medium"
                style={{ color: 'var(--ink-secondary)' }}
              >
                Опис <span style={{ color: 'var(--ink-muted)' }}>(необов’язково)</span>
              </label>
              <input
                id="new-deck-desc"
                type="text"
                value={newDesc}
                onChange={(e) => setNewDesc(e.target.value)}
                placeholder="Слова зі статей і книжок"
                className="wp-input"
              />
            </div>
          </div>

          {createError && (
            <p className="mt-3 text-xs" style={{ color: 'var(--rate-1-ink)' }}>
              {createError}
            </p>
          )}

          <div className="mt-4 flex items-center justify-end gap-2">
            <button
              type="button"
              onClick={() => setShowCreateForm(false)}
              className="wp-btn-secondary text-sm"
            >
              Скасувати
            </button>
            <button type="submit" disabled={creating} className="wp-btn-primary text-sm">
              {creating && <Loader2 className="h-4 w-4 animate-spin" />}
              <span>Створити</span>
            </button>
          </div>
        </form>
      )}

      {/* Loading Skeleton */}
      {loading && decks.length === 0 ? (
        <div className="space-y-3">
          {[1, 2, 3].map((n) => (
            <div
              key={n}
              className="wp-surface h-[112px] animate-pulse rounded-2xl p-5"
              style={{ opacity: 0.65 }}
            />
          ))}
        </div>
      ) : decks.length === 0 ? (
        /* Minimalist Empty State */
        <div className="animate-fade-up wp-elevated rounded-2xl px-6 py-12 text-center sm:px-10">
          <div
            className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl"
            style={{
              backgroundColor: 'var(--bg-canvas)',
              border: '1px solid var(--border-subtle)',
              color: 'var(--ink-secondary)',
            }}
          >
            <Layers className="h-5 w-5" strokeWidth={1.6} />
          </div>
          <h2
            className="mt-4 text-lg font-semibold tracking-[-0.02em]"
            style={{ color: 'var(--ink-primary)' }}
          >
            Поки немає жодної колоди
          </h2>
          <p
            className="mx-auto mt-1.5 max-w-sm text-sm leading-relaxed"
            style={{ color: 'var(--ink-secondary)' }}
          >
            Імпортуйте готовий список слів із CSV-файлу або почніть із прикладу колоди, щоб спробувати алгоритм
            FSRS-5.
          </p>

          {sampleError && (
            <p className="mt-3 text-xs" style={{ color: 'var(--rate-1-ink)' }}>
              {sampleError}
            </p>
          )}

          <div className="mt-6 flex flex-col items-center justify-center gap-2.5 sm:flex-row">
            <button
              type="button"
              onClick={() => onOpenCsvImport(null)}
              className="wp-btn-primary w-full sm:w-auto"
            >
              <FileSpreadsheet className="h-4 w-4" strokeWidth={1.75} />
              <span>Імпортувати CSV</span>
            </button>
            <button
              type="button"
              disabled={loadingSample}
              onClick={handleLoadSample}
              className="wp-btn-secondary w-full sm:w-auto"
            >
              {loadingSample ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Sparkles className="h-4 w-4" strokeWidth={1.75} />
              )}
              <span>Завантажити приклад колоди</span>
            </button>
          </div>
        </div>
      ) : (
        /* Deck List */
        <div className="space-y-3">
          {decks.map((deck) => {
            const masteryPct =
              deck.totalCards > 0 ? Math.min(100, Math.round((deck.masteredCount / deck.totalCards) * 100)) : 0;
            const hasDue = deck.dueCount > 0;

            return (
              <article
                key={deck.id}
                onClick={() => onSelectStudy(deck)}
                role="button"
                tabIndex={0}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    onSelectStudy(deck);
                  }
                }}
                className="group wp-elevated relative rounded-2xl p-4 transition-all duration-150 hover:border-[var(--border-strong)] sm:p-5 cursor-pointer"
              >
                <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <h2
                        className="truncate text-base font-semibold tracking-[-0.015em]"
                        style={{ color: 'var(--ink-primary)' }}
                      >
                        {deck.name}
                      </h2>
                      {hasDue ? (
                        <span
                          className="inline-flex items-center rounded-full px-2.5 py-0.5 text-[11px] font-medium tabular-nums"
                          style={{
                            backgroundColor: 'var(--accent-bg)',
                            color: 'var(--accent-ink)',
                          }}
                        >
                          До повторення: {deck.dueCount}
                        </span>
                      ) : (
                        <span
                          className="inline-flex items-center rounded-full px-2.5 py-0.5 text-[11px] font-medium"
                          style={{
                            backgroundColor: 'var(--bg-pill)',
                            color: 'var(--ink-muted)',
                          }}
                        >
                          {deck.totalCards === 0 ? 'Порожня' : 'На сьогодні все'}
                        </span>
                      )}
                    </div>

                    {deck.description && (
                      <p
                        className="mt-1 line-clamp-1 text-xs"
                        style={{ color: 'var(--ink-secondary)' }}
                      >
                        {deck.description}
                      </p>
                    )}

                    {/* Meta metrics */}
                    <div
                      className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs tabular-nums"
                      style={{ color: 'var(--ink-muted)' }}
                    >
                      <span>Усього: {formatCardCount(deck.totalCards)}</span>
                      {deck.newCount > 0 && <span>Нових: {deck.newCount}</span>}
                      {deck.masteredCount > 0 && (
                        <span>
                          Засвоєно: {deck.masteredCount} ({masteryPct}%)
                        </span>
                      )}
                    </div>

                    {/* Thin monochrome mastery bar */}
                    <div
                      className="mt-3 h-1 w-full overflow-hidden rounded-full"
                      style={{ backgroundColor: 'var(--bg-active)' }}
                      aria-label={`Засвоєно ${masteryPct}%`}
                    >
                      <div
                        className="h-full rounded-full transition-all duration-300"
                        style={{
                          width: `${masteryPct}%`,
                          backgroundColor: 'var(--ink-primary)',
                          opacity: masteryPct > 0 ? 0.72 : 0,
                        }}
                      />
                    </div>
                  </div>

                  {/* Deck actions */}
                  <div
                    className="flex items-center justify-between gap-1.5 sm:justify-end sm:pl-2"
                    onClick={(e) => e.stopPropagation()}
                  >
                    <div className="flex items-center gap-1">
                      <button
                        type="button"
                        onClick={() => onOpenDetail(deck)}
                        className="wp-btn-icon px-2.5 gap-1.5 text-xs font-medium"
                        aria-label={`Картки колоди ${deck.name}`}
                        title="Картки та налаштування"
                      >
                        <SlidersHorizontal className="h-4 w-4" strokeWidth={1.75} />
                        <span className="sm:hidden">Картки</span>
                      </button>

                      <button
                        type="button"
                        onClick={() => onOpenCsvImport(deck.id)}
                        className="wp-btn-icon px-2.5 gap-1.5 text-xs font-medium"
                        aria-label={`Імпорт CSV до колоди ${deck.name}`}
                        title="Імпорт CSV"
                      >
                        <FileSpreadsheet className="h-4 w-4" strokeWidth={1.75} />
                        <span className="sm:hidden">CSV</span>
                      </button>
                    </div>

                    <button
                      type="button"
                      onClick={() => onSelectStudy(deck)}
                      className={hasDue ? 'wp-btn-primary text-sm px-4' : 'wp-btn-secondary text-sm px-4'}
                    >
                      <span>Вчити</span>
                      <ArrowRight className="h-4 w-4 transition-transform group-hover:translate-x-0.5" strokeWidth={1.8} />
                    </button>
                  </div>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </main>
  );
}
