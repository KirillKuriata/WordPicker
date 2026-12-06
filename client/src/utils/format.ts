import type { CardState } from '../types';

export function pluralizeRu(count: number, one: string, few: string, many: string): string {
  const abs = Math.abs(Math.floor(count));
  const mod100 = abs % 100;
  const mod10 = abs % 10;
  if (mod100 >= 11 && mod100 <= 19) return many;
  if (mod10 === 1) return one;
  if (mod10 >= 2 && mod10 <= 4) return few;
  return many;
}

export function formatCardCount(count: number): string {
  return `${count} ${pluralizeRu(count, 'карточка', 'карточки', 'карточек')}`;
}

export function formatDayCount(count: number): string {
  return `${count} ${pluralizeRu(count, 'день', 'дня', 'дней')}`;
}

export function formatRowCount(count: number): string {
  return `${count} ${pluralizeRu(count, 'строка', 'строки', 'строк')}`;
}

export function getCardStateLabel(state: CardState): string {
  switch (state) {
    case 'new':
      return 'Новая';
    case 'learning':
      return 'Изучение';
    case 'review':
      return 'Повторение';
    case 'relearning':
      return 'Повторное изучение';
  }
}

export function formatNextDueAt(isoString: string | null): string {
  if (!isoString) return 'пока не запланировано';
  const date = new Date(isoString);
  if (Number.isNaN(date.getTime())) return 'скоро';

  const now = new Date();
  const diffMs = date.getTime() - now.getTime();
  if (diffMs <= 60_000) {
    return 'меньше чем через минуту';
  }

  const diffMin = Math.round(diffMs / 60_000);
  if (diffMin < 60) {
    return `через ${diffMin} ${pluralizeRu(diffMin, 'минуту', 'минуты', 'минут')}`;
  }

  const timeStr = date.toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit' });

  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  const startOfDate = new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
  const dayDiff = Math.round((startOfDate - startOfToday) / 86_400_000);

  if (dayDiff === 0) {
    return `сегодня в ${timeStr}`;
  }
  if (dayDiff === 1) {
    return `завтра в ${timeStr}`;
  }

  const dateStr = date.toLocaleDateString('ru-RU', { day: 'numeric', month: 'short' });
  return `${dateStr} в ${timeStr}`;
}

export function formatDueShort(isoString: string, state: CardState): string {
  if (state === 'new') return 'Новая';
  const date = new Date(isoString);
  if (Number.isNaN(date.getTime())) return '';
  const now = Date.now();
  if (date.getTime() <= now) return 'К повторению';
  return formatNextDueAt(isoString);
}

export function deckNameFromFilename(filename: string): string {
  return filename
    .replace(/\.[^.]+$/, '')
    .replace(/[_-]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

export function downloadSampleCsv(): void {
  const rows = [
    ['Лицевая сторона', 'Обратная сторона', 'Заметка'],
    ['ephemeral', 'мимолётный, недолговечный', 'Ephemeral beauty of cherry blossoms'],
    ['resilient', 'устойчивый, быстро восстанавливающийся', 'A resilient system handles spikes gracefully'],
    ['ubiquitous', 'повсеместный, вездесущий', 'Smartphones have become ubiquitous'],
    ['serendipity', 'счастливая случайность', 'Finding that book was pure serendipity'],
    ['concise', 'лаконичный, краткий', 'Keep your notes concise and structured'],
    ['pragmatic', 'прагматичный, практичный', 'We took a pragmatic approach to the release'],
  ];

  const csvContent =
    '\uFEFF' +
    rows
      .map((row) =>
        row
          .map((cell) => {
            if (/[",;\n\r]/.test(cell)) {
              return `"${cell.replace(/"/g, '""')}"`;
            }
            return cell;
          })
          .join(',')
      )
      .join('\r\n');

  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = 'wordpicker-primer.csv';
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}
