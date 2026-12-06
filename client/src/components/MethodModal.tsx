import { useEffect } from 'react';
import { X } from 'lucide-react';

interface MethodModalProps {
  onClose: () => void;
}

export function MethodModal({ onClose }: MethodModalProps) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center p-0 sm:items-center sm:p-4"
      style={{ backgroundColor: 'rgba(17, 17, 19, 0.52)', backdropFilter: 'blur(4px)' }}
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
      role="dialog"
      aria-modal="true"
      aria-labelledby="method-modal-title"
    >
      <div
        className="animate-fade-up w-full max-w-lg overflow-hidden rounded-t-3xl sm:rounded-2xl"
        style={{
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-subtle)',
          boxShadow: 'var(--shadow-modal)',
        }}
      >
        <div
          className="flex items-center justify-between px-5 py-4 sm:px-6"
          style={{ borderBottom: '1px solid var(--border-subtle)' }}
        >
          <div>
            <p className="text-[11px] font-medium uppercase tracking-[0.08em]" style={{ color: 'var(--ink-muted)' }}>
              Алгоритм памяти
            </p>
            <h2
              id="method-modal-title"
              className="mt-0.5 text-lg font-semibold tracking-[-0.02em]"
              style={{ color: 'var(--ink-primary)' }}
            >
              Как работает FSRS-5
            </h2>
          </div>
          <button type="button" onClick={onClose} className="wp-btn-icon" aria-label="Закрыть">
            <X className="h-5 w-5" strokeWidth={1.75} />
          </button>
        </div>

        <div className="max-h-[75dvh] space-y-5 overflow-y-auto px-5 py-5 pb-safe-4 text-sm leading-relaxed sm:px-6 sm:pb-6">
          <p style={{ color: 'var(--ink-secondary)' }}>
            <strong style={{ color: 'var(--ink-primary)' }}>FSRS-5</strong> (Free Spaced Repetition Scheduler) —
            современный алгоритм интервальных повторений, обученный на сотнях миллионов реальных повторений. В отличие от
            устаревших схем с фиксированными коэффициентами, он моделирует вашу память по трём параметрам{' '}
            <strong style={{ color: 'var(--ink-primary)' }}>DSR</strong>:
          </p>

          <div className="grid gap-2.5">
            {[
              {
                code: 'D',
                title: 'Сложность (Difficulty)',
                desc: 'Насколько непроста конкретная карточка лично для вас. Сложные слова возвращаются чаще.',
              },
              {
                code: 'S',
                title: 'Стабильность (Stability)',
                desc: 'Число дней, за которое вероятность вспомнить карточку падает со 100% до 90%.',
              },
              {
                code: 'R',
                title: 'Вероятность вспоминания (Retrievability)',
                desc: 'Оценка шанса вспомнить ответ прямо сейчас. Карточка показывается ровно в момент, когда пора укрепить след памяти.',
              },
            ].map((item) => (
              <div
                key={item.code}
                className="flex gap-3.5 rounded-xl p-3.5"
                style={{
                  backgroundColor: 'var(--bg-surface-subtle)',
                  border: '1px solid var(--border-subtle)',
                }}
              >
                <div
                  className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-xs font-semibold"
                  style={{
                    backgroundColor: 'var(--bg-pill)',
                    color: 'var(--ink-primary)',
                  }}
                >
                  {item.code}
                </div>
                <div>
                  <div className="font-medium" style={{ color: 'var(--ink-primary)' }}>
                    {item.title}
                  </div>
                  <div className="mt-0.5 text-xs leading-relaxed" style={{ color: 'var(--ink-secondary)' }}>
                    {item.desc}
                  </div>
                </div>
              </div>
            ))}
          </div>

          <div className="space-y-2.5">
            <h3 className="text-xs font-semibold uppercase tracking-[0.06em]" style={{ color: 'var(--ink-muted)' }}>
              Три оценки после переворота
            </h3>
            <div className="space-y-2">
              <div className="flex items-start gap-2.5">
                <span
                  className="mt-1.5 h-2 w-2 shrink-0 rounded-full"
                  style={{ backgroundColor: 'var(--rate-1-dot)' }}
                />
                <p className="text-xs leading-relaxed" style={{ color: 'var(--ink-secondary)' }}>
                  <strong style={{ color: 'var(--ink-primary)' }}>Неправильно (1)</strong> — ответ не вспомнился.
                  Карточка возвращается в короткий шаг повторения через несколько минут, а её сложность растёт.
                </p>
              </div>
              <div className="flex items-start gap-2.5">
                <span
                  className="mt-1.5 h-2 w-2 shrink-0 rounded-full"
                  style={{ backgroundColor: 'var(--rate-2-dot)' }}
                />
                <p className="text-xs leading-relaxed" style={{ color: 'var(--ink-secondary)' }}>
                  <strong style={{ color: 'var(--ink-primary)' }}>Почти правильно (2)</strong> — вспомнили с усилием
                  или неточностью. Интервал увеличивается осторожно, чтобы закрепить материал.
                </p>
              </div>
              <div className="flex items-start gap-2.5">
                <span
                  className="mt-1.5 h-2 w-2 shrink-0 rounded-full"
                  style={{ backgroundColor: 'var(--rate-3-dot)' }}
                />
                <p className="text-xs leading-relaxed" style={{ color: 'var(--ink-secondary)' }}>
                  <strong style={{ color: 'var(--ink-primary)' }}>Правильно (3)</strong> — уверенный и точный ответ.
                  Стабильность заметно растёт, а следующий показ отодвигается на оптимальный срок.
                </p>
              </div>
            </div>
          </div>

          <div
            className="rounded-xl p-3.5 text-xs leading-relaxed"
            style={{
              backgroundColor: 'var(--bg-surface-subtle)',
              border: '1px solid var(--border-subtle)',
              color: 'var(--ink-secondary)',
            }}
          >
            <strong style={{ color: 'var(--ink-primary)' }}>Цель 90% вспоминания</strong> — золотой баланс: вы не
            тратите время на слишком частые повторения уже знакомых слов, но и не забываете их до того, как они снова
            появятся в стопке.
          </div>

          <button type="button" onClick={onClose} className="wp-btn-primary w-full">
            Понятно
          </button>
        </div>
      </div>
    </div>
  );
}
