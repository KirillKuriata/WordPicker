import type { CardState } from '../types';

export function pluralizeUk(count: number, one: string, few: string, many: string): string {
  const abs = Math.abs(Math.floor(count));
  const mod100 = abs % 100;
  const mod10 = abs % 10;
  if (mod100 >= 11 && mod100 <= 19) return many;
  if (mod10 === 1) return one;
  if (mod10 >= 2 && mod10 <= 4) return few;
  return many;
}

export function formatCardCount(count: number): string {
  return `${count} ${pluralizeUk(count, 'картка', 'картки', 'карток')}`;
}

export function formatDayCount(count: number): string {
  return `${count} ${pluralizeUk(count, 'день', 'дні', 'днів')}`;
}

export function formatRowCount(count: number): string {
  return `${count} ${pluralizeUk(count, 'рядок', 'рядки', 'рядків')}`;
}

export function getCardStateLabel(state: CardState): string {
  switch (state) {
    case 'new':
      return 'Нова';
    case 'learning':
      return 'Вивчення';
    case 'review':
      return 'Повторення';
    case 'relearning':
      return 'Повторне вивчення';
  }
}

export function formatNextDueAt(isoString: string | null): string {
  if (!isoString) return 'поки не заплановано';
  const date = new Date(isoString);
  if (Number.isNaN(date.getTime())) return 'скоро';

  const now = new Date();
  const diffMs = date.getTime() - now.getTime();
  if (diffMs <= 60_000) {
    return 'менш ніж за хвилину';
  }

  const diffMin = Math.round(diffMs / 60_000);
  if (diffMin < 60) {
    return `за ${diffMin} ${pluralizeUk(diffMin, 'хвилину', 'хвилини', 'хвилин')}`;
  }

  const timeStr = date.toLocaleTimeString('uk-UA', { hour: '2-digit', minute: '2-digit' });
  const prep = date.getHours() === 11 ? 'об' : 'о';

  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime();
  const startOfDate = new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime();
  const dayDiff = Math.round((startOfDate - startOfToday) / 86_400_000);

  if (dayDiff === 0) {
    return `сьогодні ${prep} ${timeStr}`;
  }
  if (dayDiff === 1) {
    return `завтра ${prep} ${timeStr}`;
  }

  const dateStr = date.toLocaleDateString('uk-UA', { day: 'numeric', month: 'short' });
  return `${dateStr} ${prep} ${timeStr}`;
}

export function formatDueShort(isoString: string, state: CardState): string {
  if (state === 'new') return 'Нова';
  const date = new Date(isoString);
  if (Number.isNaN(date.getTime())) return '';
  const now = Date.now();
  if (date.getTime() <= now) return 'До повторення';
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
    ['Лицьова сторона', 'Зворотна сторона', 'Примітка'],
    ['ephemeral', 'швидкоплинний, недовговічний', 'Ephemeral beauty of cherry blossoms'],
    ['resilient', 'стійкий, такий, що швидко відновлюється', 'A resilient system handles spikes gracefully'],
    ['ubiquitous', 'повсюдний, всюдисущий', 'Smartphones have become ubiquitous'],
    ['serendipity', 'щаслива випадковість', 'Finding that book was pure serendipity'],
    ['concise', 'лаконічний, стислий', 'Keep your notes concise and structured'],
    ['pragmatic', 'прагматичний, практичний', 'We took a pragmatic approach to the release'],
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
  link.download = 'wordpicker-pryklad.csv';
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  URL.revokeObjectURL(url);
}
