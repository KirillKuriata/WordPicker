import { HelpCircle, LogOut, Moon, Sun } from 'lucide-react';
import type { ThemeMode, User } from '../types';

interface HeaderProps {
  user: User;
  theme: ThemeMode;
  onToggleTheme: () => void;
  onOpenMethod: () => void;
  onLogout: () => void;
  onGoHome: () => void;
}

export function BrandMark({ size = 24 }: { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 32 32"
      fill="none"
      aria-hidden="true"
      className="shrink-0"
    >
      <rect width="32" height="32" rx="8" fill="var(--accent-bg)" />
      <rect
        x="8"
        y="8"
        width="15"
        height="11"
        rx="2.5"
        fill="var(--accent-ink)"
        fillOpacity="0.28"
        transform="rotate(-6 15.5 13.5)"
      />
      <rect x="8.5" y="11.5" width="15" height="11.5" rx="2.5" fill="var(--accent-ink)" />
      <rect x="11.5" y="15.5" width="9" height="1.5" rx="0.75" fill="var(--accent-bg)" />
      <rect x="13" y="18.25" width="6" height="1.25" rx="0.625" fill="var(--accent-bg)" fillOpacity="0.45" />
    </svg>
  );
}

export function Header({
  user,
  theme,
  onToggleTheme,
  onOpenMethod,
  onLogout,
  onGoHome,
}: HeaderProps) {
  return (
    <header
      className="sticky top-0 z-30 pt-safe backdrop-blur-md"
      style={{
        backgroundColor: 'color-mix(in srgb, var(--bg-canvas) 84%, transparent)',
        borderBottom: '1px solid var(--border-subtle)',
      }}
    >
      <div className="mx-auto flex h-14 max-w-3xl items-center justify-between px-4 sm:px-6">
        <button
          type="button"
          onClick={onGoHome}
          className="flex min-h-[44px] items-center gap-2.5 rounded-xl pr-2 text-left transition-opacity hover:opacity-80 cursor-pointer"
          aria-label="WordPicker — На главную"
        >
          <BrandMark size={26} />
          <span
            className="text-[16px] font-semibold tracking-[-0.02em]"
            style={{ color: 'var(--ink-primary)' }}
          >
            WordPicker
          </span>
        </button>

        <div className="flex items-center gap-1">
          <button
            type="button"
            onClick={onOpenMethod}
            className="wp-btn-icon px-2.5 gap-1.5 text-xs font-medium"
            aria-label="О методе FSRS-5"
            title="Как работает FSRS-5"
          >
            <HelpCircle className="h-[17px] w-[17px]" strokeWidth={1.75} />
            <span className="hidden sm:inline tracking-[-0.01em]">FSRS-5</span>
          </button>

          <button
            type="button"
            onClick={onToggleTheme}
            className="wp-btn-icon"
            aria-label={theme === 'light' ? 'Включить тёмную тему' : 'Включить светлую тему'}
            title={theme === 'light' ? 'Тёмная тема' : 'Светлая тема'}
          >
            {theme === 'light' ? (
              <Moon className="h-[18px] w-[18px]" strokeWidth={1.75} />
            ) : (
              <Sun className="h-[18px] w-[18px]" strokeWidth={1.75} />
            )}
          </button>

          <div
            className="mx-1 hidden h-4 w-px sm:block"
            style={{ backgroundColor: 'var(--border-subtle)' }}
            aria-hidden="true"
          />

          <span
            className="hidden max-w-[140px] truncate px-1.5 text-xs sm:inline"
            style={{ color: 'var(--ink-muted)' }}
            title={user.email}
          >
            {user.name || user.email}
          </span>

          <button
            type="button"
            onClick={onLogout}
            className="wp-btn-icon"
            aria-label="Выйти из аккаунта"
            title="Выйти"
          >
            <LogOut className="h-[17px] w-[17px]" strokeWidth={1.75} />
          </button>
        </div>
      </div>
    </header>
  );
}
