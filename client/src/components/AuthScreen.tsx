import { useState, type FormEvent } from 'react';
import { HelpCircle, Loader2, Moon, Sun } from 'lucide-react';
import { api, ApiError } from '../api';
import type { ThemeMode, User } from '../types';
import { BrandMark } from './Header';

interface AuthScreenProps {
  theme: ThemeMode;
  onToggleTheme: () => void;
  onOpenMethod: () => void;
  onSuccess: (user: User) => void;
}

export function AuthScreen({
  theme,
  onToggleTheme,
  onOpenMethod,
  onSuccess,
}: AuthScreenProps) {
  const [mode, setMode] = useState<'login' | 'register'>('login');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [name, setName] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const switchMode = (nextMode: 'login' | 'register') => {
    setMode(nextMode);
    setError(null);
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);

    const trimmedEmail = email.trim();
    if (!trimmedEmail) {
      setError('Введите электронную почту.');
      return;
    }
    if (!password || password.length < 6) {
      setError('Пароль должен содержать не менее 6 символов.');
      return;
    }

    setLoading(true);
    try {
      if (mode === 'login') {
        const res = await api.login({ email: trimmedEmail, password });
        onSuccess(res.user);
      } else {
        const res = await api.register({
          email: trimmedEmail,
          password,
          name: name.trim() || undefined,
        });
        onSuccess(res.user);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.message);
      } else {
        setError('Произошла ошибка. Попробуйте ещё раз.');
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex min-h-[100dvh] flex-col justify-between pt-safe pb-safe">
      {/* Subtle top utility bar */}
      <div className="mx-auto flex w-full max-w-md items-center justify-end gap-1 px-4 pt-3">
        <button
          type="button"
          onClick={onOpenMethod}
          className="wp-btn-icon px-2.5 gap-1.5 text-xs font-medium"
          aria-label="О методе FSRS-5"
        >
          <HelpCircle className="h-[17px] w-[17px]" strokeWidth={1.75} />
          <span>FSRS-5</span>
        </button>
        <button
          type="button"
          onClick={onToggleTheme}
          className="wp-btn-icon"
          aria-label={theme === 'light' ? 'Включить тёмную тему' : 'Включить светлую тему'}
        >
          {theme === 'light' ? (
            <Moon className="h-[18px] w-[18px]" strokeWidth={1.75} />
          ) : (
            <Sun className="h-[18px] w-[18px]" strokeWidth={1.75} />
          )}
        </button>
      </div>

      {/* Centered Auth Card */}
      <main className="mx-auto flex w-full max-w-[400px] flex-1 flex-col justify-center px-5 py-8">
        <div className="animate-fade-up">
          <div className="mb-8 flex flex-col items-center text-center">
            <BrandMark size={44} />
            <h1
              className="mt-4 text-2xl font-semibold tracking-[-0.03em]"
              style={{ color: 'var(--ink-primary)' }}
            >
              WordPicker
            </h1>
            <p className="mt-1.5 text-sm" style={{ color: 'var(--ink-muted)' }}>
              Интервальные повторения · FSRS-5
            </p>
          </div>

          <div className="wp-elevated rounded-2xl p-6 sm:p-7">
            {/* Segmented control */}
            <div
              className="mb-6 grid grid-cols-2 rounded-xl p-1"
              style={{
                backgroundColor: 'var(--bg-canvas)',
                border: '1px solid var(--border-subtle)',
              }}
              role="tablist"
            >
              <button
                type="button"
                role="tab"
                aria-selected={mode === 'login'}
                onClick={() => switchMode('login')}
                className="min-h-[40px] rounded-lg text-sm font-medium transition-all cursor-pointer"
                style={
                  mode === 'login'
                    ? {
                        backgroundColor: 'var(--bg-surface)',
                        color: 'var(--ink-primary)',
                        boxShadow: '0 1px 2px rgba(0, 0, 0, 0.06)',
                      }
                    : { color: 'var(--ink-muted)' }
                }
              >
                Вход
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={mode === 'register'}
                onClick={() => switchMode('register')}
                className="min-h-[40px] rounded-lg text-sm font-medium transition-all cursor-pointer"
                style={
                  mode === 'register'
                    ? {
                        backgroundColor: 'var(--bg-surface)',
                        color: 'var(--ink-primary)',
                        boxShadow: '0 1px 2px rgba(0, 0, 0, 0.06)',
                      }
                    : { color: 'var(--ink-muted)' }
                }
              >
                Регистрация
              </button>
            </div>

            <form onSubmit={handleSubmit} className="space-y-4" noValidate>
              {mode === 'register' && (
                <div>
                  <label
                    htmlFor="auth-name"
                    className="mb-1.5 block text-xs font-medium"
                    style={{ color: 'var(--ink-secondary)' }}
                  >
                    Имя <span style={{ color: 'var(--ink-muted)' }}>(необязательно)</span>
                  </label>
                  <input
                    id="auth-name"
                    type="text"
                    autoComplete="name"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder="Например, Алексей"
                    className="wp-input"
                  />
                </div>
              )}

              <div>
                <label
                  htmlFor="auth-email"
                  className="mb-1.5 block text-xs font-medium"
                  style={{ color: 'var(--ink-secondary)' }}
                >
                  Электронная почта
                </label>
                <input
                  id="auth-email"
                  type="email"
                  autoComplete="email"
                  inputMode="email"
                  required
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="name@example.com"
                  className="wp-input"
                />
              </div>

              <div>
                <label
                  htmlFor="auth-password"
                  className="mb-1.5 block text-xs font-medium"
                  style={{ color: 'var(--ink-secondary)' }}
                >
                  Пароль
                </label>
                <input
                  id="auth-password"
                  type="password"
                  autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder={mode === 'register' ? 'Минимум 6 символов' : '••••••••'}
                  className="wp-input"
                />
              </div>

              {error && (
                <div
                  role="alert"
                  className="rounded-xl px-3.5 py-2.5 text-sm leading-snug"
                  style={{
                    backgroundColor: 'var(--rate-1-bg)',
                    border: '1px solid var(--rate-1-border)',
                    color: 'var(--rate-1-ink)',
                  }}
                >
                  {error}
                </div>
              )}

              <button type="submit" disabled={loading} className="wp-btn-primary mt-2 w-full">
                {loading && <Loader2 className="h-4 w-4 animate-spin" />}
                <span>{mode === 'login' ? 'Войти' : 'Создать аккаунт'}</span>
              </button>
            </form>
          </div>
        </div>
      </main>

      <footer className="pb-5 text-center text-xs" style={{ color: 'var(--ink-muted)' }}>
        Минимум лишнего. Максимум запоминания.
      </footer>
    </div>
  );
}
