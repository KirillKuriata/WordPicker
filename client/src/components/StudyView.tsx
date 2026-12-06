import { useCallback, useEffect, useRef, useState } from 'react';
import {
  ArrowLeft,
  Check,
  FileSpreadsheet,
  Loader2,
  RotateCw,
  SlidersHorizontal,
} from 'lucide-react';
import { api, ApiError } from '../api';
import type { DeckSummary, Rating, StudyQueueResponse } from '../types';
import { formatCardCount, formatNextDueAt, getCardStateLabel } from '../utils/format';

interface StudyViewProps {
  deck: DeckSummary;
  onBack: () => void;
  onOpenDetail: (deck: DeckSummary) => void;
  onOpenCsvImport: (deckId: number) => void;
  onSessionChange: () => void;
}

function getAdaptiveTextClass(text: string): string {
  const len = text.trim().length;
  if (len <= 24) return 'text-3xl sm:text-4xl font-semibold tracking-[-0.025em] leading-tight';
  if (len <= 70) return 'text-2xl sm:text-[28px] font-medium tracking-[-0.02em] leading-snug';
  if (len <= 160) return 'text-lg sm:text-xl font-normal leading-relaxed';
  return 'text-base sm:text-lg font-normal leading-relaxed';
}

export function StudyView({
  deck: initialDeck,
  onBack,
  onOpenDetail,
  onOpenCsvImport,
  onSessionChange,
}: StudyViewProps) {
  const [queue, setQueue] = useState<StudyQueueResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [isFlipped, setIsFlipped] = useState(false);
  const [hasFlipped, setHasFlipped] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [cardTransitionKey, setCardTransitionKey] = useState(0);

  // Session counters
  const [sessionReviewed, setSessionReviewed] = useState(0);
  const [sessionCorrect, setSessionCorrect] = useState(0);

  const cardShownAtRef = useRef<number>(Date.now());
  const deckId = initialDeck.id;

  const loadNextCard = useCallback(async () => {
    setError(null);
    try {
      const res = await api.getStudyCard(deckId);
      setIsFlipped(false);
      setHasFlipped(false);
      setQueue(res);
      setCardTransitionKey((k) => k + 1);
      cardShownAtRef.current = Date.now();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Не удалось загрузить карточку.');
    } finally {
      setLoading(false);
    }
  }, [deckId]);

  useEffect(() => {
    setLoading(true);
    loadNextCard();
  }, [loadNextCard]);

  const activeDeck = queue?.deck ?? initialDeck;
  const card = queue?.card ?? null;
  const remainingTotal = queue?.remaining.total ?? 0;

  const handleFlip = useCallback(() => {
    if (!card || submitting) return;
    setIsFlipped((prev) => !prev);
    setHasFlipped(true);
  }, [card, submitting]);

  const handleRate = useCallback(
    async (rating: Rating) => {
      if (!card || !hasFlipped || submitting) return;
      setSubmitting(true);
      setError(null);

      const durationMs = Math.min(600_000, Math.max(0, Date.now() - cardShownAtRef.current));
      try {
        await api.reviewCard(card.id, { rating, durationMs });
        setSessionReviewed((c) => c + 1);
        if (rating === 3) {
          setSessionCorrect((c) => c + 1);
        }
        onSessionChange();
        await loadNextCard();
      } catch (err) {
        setError(err instanceof ApiError ? err.message : 'Не удалось сохранить оценку.');
      } finally {
        setSubmitting(false);
      }
    },
    [card, hasFlipped, submitting, onSessionChange, loadNextCard]
  );

  // Desktop keyboard shortcuts
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      if (target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName)) return;
      if (e.metaKey || e.ctrlKey || e.altKey) return;

      if (e.key === 'Escape') {
        e.preventDefault();
        onBack();
        return;
      }

      if (!card || submitting) return;

      if (e.code === 'Space' || e.key === 'Enter') {
        e.preventDefault();
        handleFlip();
        return;
      }

      if (hasFlipped) {
        if (e.key === '1') {
          e.preventDefault();
          handleRate(1);
        } else if (e.key === '2') {
          e.preventDefault();
          handleRate(2);
        } else if (e.key === '3') {
          e.preventDefault();
          handleRate(3);
        }
      }
    };

    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [card, hasFlipped, submitting, handleFlip, handleRate, onBack]);

  const progressTotal = sessionReviewed + remainingTotal;
  const progressPct = progressTotal > 0 ? Math.min(100, Math.round((sessionReviewed / progressTotal) * 100)) : 0;

  return (
    <main className="mx-auto flex w-full max-w-xl flex-1 flex-col px-4 pt-4 pb-6 pb-safe-4 sm:px-6 sm:pt-6">
      {/* Study Top Bar */}
      <div className="mb-4 flex items-center justify-between gap-2">
        <button
          type="button"
          onClick={onBack}
          className="wp-btn-icon -ml-2 px-2.5 gap-1.5 text-sm font-medium"
          aria-label="Вернуться к стопкам"
        >
          <ArrowLeft className="h-[18px] w-[18px]" strokeWidth={1.8} />
          <span>Стопки</span>
        </button>

        <div className="min-w-0 flex-1 text-center">
          <h1
            className="truncate text-sm font-semibold tracking-[-0.01em]"
            style={{ color: 'var(--ink-primary)' }}
          >
            {activeDeck.name}
          </h1>
        </div>

        <div className="flex items-center gap-1.5">
          {card && (
            <span
              className="rounded-full px-2.5 py-1 text-xs font-medium tabular-nums"
              style={{
                backgroundColor: 'var(--bg-pill)',
                color: 'var(--ink-secondary)',
              }}
            >
              Осталось: {remainingTotal}
            </span>
          )}
          <button
            type="button"
            onClick={() => onOpenDetail(activeDeck)}
            className="wp-btn-icon -mr-2"
            aria-label="Карточки стопки"
            title="Карточки стопки"
          >
            <SlidersHorizontal className="h-[17px] w-[17px]" strokeWidth={1.75} />
          </button>
        </div>
      </div>

      {/* Subtle Progress Bar */}
      <div
        className="mb-6 h-1 w-full overflow-hidden rounded-full"
        style={{ backgroundColor: 'var(--bg-active)' }}
      >
        <div
          className="h-full rounded-full transition-all duration-300"
          style={{
            width: `${card ? progressPct : 100}%`,
            backgroundColor: 'var(--ink-primary)',
            opacity: 0.72,
          }}
        />
      </div>

      {error && (
        <div
          role="alert"
          className="mb-4 rounded-xl px-4 py-3 text-sm"
          style={{
            backgroundColor: 'var(--rate-1-bg)',
            border: '1px solid var(--rate-1-border)',
            color: 'var(--rate-1-ink)',
          }}
        >
          {error}
        </div>
      )}

      {/* Main Content Area */}
      {loading ? (
        <div className="flex flex-1 items-center justify-center py-16">
          <Loader2 className="h-6 w-6 animate-spin" style={{ color: 'var(--ink-muted)' }} />
        </div>
      ) : !card ? (
        /* Session Complete / Empty Deck State */
        <div className="flex flex-1 flex-col items-center justify-center py-6">
          <div className="animate-fade-up wp-elevated w-full rounded-3xl px-6 py-10 text-center sm:px-8">
            <div
              className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl"
              style={{
                backgroundColor: 'var(--bg-canvas)',
                border: '1px solid var(--border-subtle)',
                color: 'var(--ink-primary)',
              }}
            >
              <Check className="h-5 w-5" strokeWidth={2} />
            </div>

            {activeDeck.totalCards === 0 ? (
              <>
                <h2
                  className="mt-5 text-xl font-semibold tracking-[-0.02em]"
                  style={{ color: 'var(--ink-primary)' }}
                >
                  В этой стопке пока нет карточек
                </h2>
                <p className="mt-2 text-sm leading-relaxed" style={{ color: 'var(--ink-secondary)' }}>
                  Добавьте карточки вручную или импортируйте готовый CSV-файл.
                </p>
                <div className="mt-7 flex flex-col gap-2.5 sm:flex-row sm:justify-center">
                  <button
                    type="button"
                    onClick={() => onOpenCsvImport(activeDeck.id)}
                    className="wp-btn-primary"
                  >
                    <FileSpreadsheet className="h-4 w-4" strokeWidth={1.75} />
                    <span>Импорт CSV</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => onOpenDetail(activeDeck)}
                    className="wp-btn-secondary"
                  >
                    <span>Добавить карточки</span>
                  </button>
                </div>
              </>
            ) : (
              <>
                <h2
                  className="mt-5 text-xl font-semibold tracking-[-0.02em]"
                  style={{ color: 'var(--ink-primary)' }}
                >
                  Стопка на сегодня пройдена
                </h2>
                <p className="mt-2 text-sm" style={{ color: 'var(--ink-secondary)' }}>
                  {queue?.nextDueAt
                    ? `Следующее повторение — ${formatNextDueAt(queue.nextDueAt)}`
                    : 'Все запланированные карточки повторены.'}
                </p>

                {sessionReviewed > 0 && (
                  <div
                    className="mx-auto mt-6 grid max-w-xs grid-cols-2 gap-2.5 rounded-2xl p-3"
                    style={{
                      backgroundColor: 'var(--bg-surface-subtle)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  >
                    <div>
                      <div className="text-[11px]" style={{ color: 'var(--ink-muted)' }}>
                        За сессию
                      </div>
                      <div
                        className="mt-0.5 text-lg font-semibold tabular-nums"
                        style={{ color: 'var(--ink-primary)' }}
                      >
                        {formatCardCount(sessionReviewed)}
                      </div>
                    </div>
                    <div>
                      <div className="text-[11px]" style={{ color: 'var(--ink-muted)' }}>
                        Точно с первого раза
                      </div>
                      <div
                        className="mt-0.5 text-lg font-semibold tabular-nums"
                        style={{ color: 'var(--ink-primary)' }}
                      >
                        {Math.round((sessionCorrect / sessionReviewed) * 100)}%
                      </div>
                    </div>
                  </div>
                )}

                <div className="mt-7 flex flex-col gap-2.5 sm:flex-row sm:justify-center">
                  <button type="button" onClick={onBack} className="wp-btn-primary">
                    Вернуться к стопкам
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
      ) : (
        /* Active 3D Flip Flashcard + Ratings */
        <div className="flex flex-1 flex-col justify-between gap-5">
          {/* 3D Card Container */}
          <div
            key={cardTransitionKey}
            className="animate-card-enter flip-scene flex flex-1 items-center"
          >
            <div
              role="button"
              tabIndex={0}
              onClick={handleFlip}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  handleFlip();
                }
              }}
              aria-label={isFlipped ? 'Перевернуть карточку на лицевую сторону' : 'Перевернуть карточку и показать ответ'}
              className={`flip-card grid min-h-[340px] w-full cursor-pointer select-none sm:min-h-[390px] ${
                isFlipped ? 'is-flipped' : ''
              }`}
            >
              {/* FRONT FACE */}
              <div
                className="flip-face col-start-1 row-start-1 flex min-h-[340px] flex-col justify-between rounded-3xl p-6 sm:min-h-[390px] sm:p-9"
                style={{ transform: 'rotateY(0deg)' }}
              >
                <div className="flex items-center justify-between gap-2">
                  <span
                    className="rounded-full px-2.5 py-1 text-[11px] font-medium"
                    style={{
                      backgroundColor: 'var(--bg-pill)',
                      color: 'var(--ink-secondary)',
                    }}
                  >
                    {getCardStateLabel(card.state)}
                  </span>
                  <span
                    className="text-[11px] font-medium uppercase tracking-[0.06em]"
                    style={{ color: 'var(--ink-muted)' }}
                  >
                    Вопрос
                  </span>
                </div>

                <div className="my-8 flex flex-1 items-center justify-center text-center">
                  <p
                    className={`break-words whitespace-pre-wrap ${getAdaptiveTextClass(card.front)}`}
                    style={{ color: 'var(--ink-primary)' }}
                  >
                    {card.front}
                  </p>
                </div>

                <div className="flex items-center justify-center gap-2 text-xs" style={{ color: 'var(--ink-muted)' }}>
                  <RotateCw className="h-3.5 w-3.5" strokeWidth={1.75} />
                  <span>Нажмите, чтобы перевернуть</span>
                  <kbd
                    className="ml-1 hidden rounded-md px-1.5 py-0.5 text-[10px] font-medium sm:inline-block"
                    style={{
                      backgroundColor: 'var(--bg-pill)',
                      color: 'var(--ink-secondary)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  >
                    Пробел
                  </kbd>
                </div>
              </div>

              {/* BACK FACE */}
              <div className="flip-face flip-face-back col-start-1 row-start-1 flex min-h-[340px] flex-col justify-between rounded-3xl p-6 sm:min-h-[390px] sm:p-9">
                {/* Original prompt for context */}
                <div>
                  <div className="flex items-center justify-between gap-2">
                    <span
                      className="text-[11px] font-medium uppercase tracking-[0.06em]"
                      style={{ color: 'var(--ink-muted)' }}
                    >
                      Ответ
                    </span>
                    <span className="inline-flex items-center gap-1 text-[11px]" style={{ color: 'var(--ink-muted)' }}>
                      <RotateCw className="h-3 w-3" strokeWidth={1.75} />
                      <span>Лицевая</span>
                    </span>
                  </div>

                  <p
                    className="mt-2.5 line-clamp-2 text-sm leading-snug"
                    style={{ color: 'var(--ink-muted)' }}
                  >
                    {card.front}
                  </p>
                  <div className="mt-3.5 h-px w-full" style={{ backgroundColor: 'var(--border-subtle)' }} />
                </div>

                {/* Main Answer + Optional Note */}
                <div className="my-6 flex flex-1 flex-col items-center justify-center text-center">
                  <p
                    className={`break-words whitespace-pre-wrap ${getAdaptiveTextClass(card.back)}`}
                    style={{ color: 'var(--ink-primary)' }}
                  >
                    {card.back}
                  </p>

                  {card.note && card.note.trim() && (
                    <div
                      className="mt-5 max-w-md rounded-xl px-4 py-2.5 text-sm leading-relaxed whitespace-pre-wrap"
                      style={{
                        backgroundColor: 'var(--bg-surface-subtle)',
                        border: '1px solid var(--border-subtle)',
                        color: 'var(--ink-secondary)',
                      }}
                    >
                      {card.note}
                    </div>
                  )}
                </div>

                {/* Subtle FSRS metadata footer */}
                <div className="flex items-center justify-center text-[11px] tabular-nums" style={{ color: 'var(--ink-muted)' }}>
                  {card.reps > 0 ? (
                    <span>
                      Стабильность: {card.stability.toFixed(1)} дн · Сложность: {card.difficulty.toFixed(1)}
                      {card.retrievability !== null
                        ? ` · Память: ${Math.round(card.retrievability * 100)}%`
                        : ''}
                    </span>
                  ) : (
                    <span>Первое знакомство с карточкой</span>
                  )}
                </div>
              </div>
            </div>
          </div>

          {/* Bottom Controls Area (Fixed height footprint so layout never jumps) */}
          <div className="min-h-[82px]">
            {!hasFlipped ? (
              <button
                type="button"
                onClick={handleFlip}
                className="wp-btn-primary h-[54px] w-full rounded-2xl text-[15px]"
              >
                Показать ответ
              </button>
            ) : (
              <div className="animate-fade-up grid grid-cols-3 gap-2 sm:gap-2.5">
                {(
                  [
                    {
                      rating: 1 as Rating,
                      label: 'Неправильно',
                      cls: 'wp-rate-1',
                      dot: 'var(--rate-1-dot)',
                      keyHint: '1',
                    },
                    {
                      rating: 2 as Rating,
                      label: 'Почти правильно',
                      cls: 'wp-rate-2',
                      dot: 'var(--rate-2-dot)',
                      keyHint: '2',
                    },
                    {
                      rating: 3 as Rating,
                      label: 'Правильно',
                      cls: 'wp-rate-3',
                      dot: 'var(--rate-3-dot)',
                      keyHint: '3',
                    },
                  ] as const
                ).map((btn) => (
                  <button
                    key={btn.rating}
                    type="button"
                    disabled={submitting}
                    onClick={() => handleRate(btn.rating)}
                    className={`${btn.cls} relative flex min-h-[68px] flex-col items-center justify-center rounded-2xl px-2 py-2.5 text-center transition-all active:scale-[0.98] disabled:opacity-50 cursor-pointer`}
                  >
                    <div className="flex items-center justify-center gap-1.5">
                      <span
                        className="h-1.5 w-1.5 shrink-0 rounded-full"
                        style={{ backgroundColor: btn.dot }}
                        aria-hidden="true"
                      />
                      <span className="text-[12px] font-medium leading-tight sm:text-sm">
                        {btn.label}
                      </span>
                    </div>
                    <span
                      className="mt-1 text-[11px] font-normal tabular-nums opacity-75"
                    >
                      {card.previews[btn.rating].intervalLabel}
                    </span>
                    <kbd
                      className="absolute top-1.5 right-2 hidden text-[10px] opacity-40 sm:inline"
                      aria-hidden="true"
                    >
                      {btn.keyHint}
                    </kbd>
                  </button>
                ))}
              </div>
            )}
          </div>
        </div>
      )}
    </main>
  );
}
