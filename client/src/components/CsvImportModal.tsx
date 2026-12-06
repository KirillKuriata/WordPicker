import { useEffect, useMemo, useRef, useState, type ChangeEvent, type DragEvent } from 'react';
import {
  Check,
  Download,
  FileSpreadsheet,
  FileText,
  Loader2,
  Upload,
  X,
} from 'lucide-react';
import { api, ApiError } from '../api';
import type {
  CsvDelimiter,
  CsvImportResponse,
  CsvPreviewResponse,
  DeckSummary,
} from '../types';
import { deckNameFromFilename, downloadSampleCsv, formatRowCount } from '../utils/format';

interface CsvImportModalProps {
  decks: DeckSummary[];
  initialDeckId?: number | null;
  onClose: () => void;
  onImported: (targetDeckId: number) => Promise<void>;
  onStartStudy?: (deckId: number) => void;
}

const CREATE_NEW_DECK = '__new__';

export function CsvImportModal({
  decks,
  initialDeckId,
  onClose,
  onImported,
  onStartStudy,
}: CsvImportModalProps) {
  const [targetDeckValue, setTargetDeckValue] = useState<string>(() => {
    if (initialDeckId && decks.some((d) => d.id === initialDeckId)) {
      return String(initialDeckId);
    }
    if (decks.length > 0) return String(decks[0].id);
    return CREATE_NEW_DECK;
  });
  const [newDeckName, setNewDeckName] = useState('');
  const [inputTab, setInputTab] = useState<'file' | 'paste'>('file');

  const [csvText, setCsvText] = useState('');
  const [fileName, setFileName] = useState<string | null>(null);
  const [isDragging, setIsDragging] = useState(false);

  const [delimiterMode, setDelimiterMode] = useState<'auto' | CsvDelimiter>('auto');
  const [hasHeader, setHasHeader] = useState(false);
  const [skipDuplicates, setSkipDuplicates] = useState(true);
  const [frontCol, setFrontCol] = useState(0);
  const [backCol, setBackCol] = useState(1);
  const [noteCol, setNoteCol] = useState<number | null>(null);

  const [preview, setPreview] = useState<CsvPreviewResponse | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [importing, setImporting] = useState(false);
  const [result, setResult] = useState<{ summary: CsvImportResponse; deckId: number; deckName: string } | null>(null);

  const fileInputRef = useRef<HTMLInputElement | null>(null);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [onClose]);

  // Debounced auto-preview when csvText or delimiterMode changes
  useEffect(() => {
    const trimmed = csvText.trim();
    if (!trimmed) {
      setPreview(null);
      setPreviewLoading(false);
      return;
    }

    let cancelled = false;
    const timer = window.setTimeout(async () => {
      setPreviewLoading(true);
      setError(null);
      try {
        const res = await api.previewCsv({
          csvText,
          delimiter: delimiterMode === 'auto' ? undefined : delimiterMode,
        });
        if (cancelled) return;
        setPreview(res);
        setHasHeader(res.suggestedHasHeader);
        setFrontCol(res.suggestedMapping.frontCol);
        setBackCol(res.suggestedMapping.backCol);
        setNoteCol(res.suggestedMapping.noteCol);
      } catch (err) {
        if (cancelled) return;
        setPreview(null);
        setError(err instanceof ApiError ? err.message : 'Не удалось разобрать CSV.');
      } finally {
        if (!cancelled) setPreviewLoading(false);
      }
    }, 240);

    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [csvText, delimiterMode]);

  const readCsvFile = async (file: File) => {
    setError(null);
    setResult(null);
    try {
      const text = await file.text();
      setFileName(file.name);
      setCsvText(text);
      const suggestedName = deckNameFromFilename(file.name);
      if (suggestedName && (!newDeckName.trim() || targetDeckValue === CREATE_NEW_DECK)) {
        setNewDeckName(suggestedName);
      }
      if (decks.length === 0) {
        setTargetDeckValue(CREATE_NEW_DECK);
      }
    } catch {
      setError('Не удалось прочитать файл. Убедитесь, что это текстовый CSV в кодировке UTF-8.');
    }
  };

  const handleFileChange = (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      void readCsvFile(file);
    }
    e.target.value = '';
  };

  const handleDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setIsDragging(false);
    const file = e.dataTransfer.files?.[0];
    if (file) {
      void readCsvFile(file);
    }
  };

  const columnCount = useMemo(() => {
    if (!preview || preview.rows.length === 0) return 0;
    return preview.rows.reduce((max, row) => Math.max(max, row.length), 0);
  }, [preview]);

  const columnOptions = useMemo(() => {
    if (!preview || columnCount === 0) return [];
    const firstRow = preview.rows[0] ?? [];
    return Array.from({ length: columnCount }, (_, idx) => {
      const sample = (firstRow[idx] ?? '').trim();
      const previewText = sample.length > 26 ? `${sample.slice(0, 26)}…` : sample;
      return {
        index: idx,
        label: previewText
          ? `Колонка ${idx + 1} (${previewText})`
          : `Колонка ${idx + 1}`,
      };
    });
  }, [preview, columnCount]);

  const previewCards = useMemo(() => {
    if (!preview) return [];
    const dataRows = hasHeader ? preview.rows.slice(1) : preview.rows;
    return dataRows.slice(0, 5).map((row) => ({
      front: (row[frontCol] ?? '').trim(),
      back: (row[backCol] ?? '').trim(),
      note: noteCol !== null ? (row[noteCol] ?? '').trim() : '',
    }));
  }, [preview, hasHeader, frontCol, backCol, noteCol]);

  const estimatedImportRows = useMemo(() => {
    if (!preview) return 0;
    return Math.max(0, preview.totalRows - (hasHeader ? 1 : 0));
  }, [preview, hasHeader]);

  const delimiterLabel = (d: CsvDelimiter) => {
    if (d === ',') return 'запятая (,)';
    if (d === ';') return 'точка с запятой (;)';
    return 'табуляция (Tab)';
  };

  const handleImport = async () => {
    setError(null);
    if (!csvText.trim() || !preview) {
      setError('Сначала выберите CSV-файл или вставьте текст.');
      return;
    }
    if (columnCount < 2) {
      setError('В CSV должно быть минимум 2 колонки: лицевая и обратная сторона.');
      return;
    }
    if (frontCol === backCol) {
      setError('Лицевая и обратная стороны должны находиться в разных колонках.');
      return;
    }

    let deckId: number;
    let deckName: string;

    setImporting(true);
    try {
      if (targetDeckValue === CREATE_NEW_DECK) {
        const trimmedName = newDeckName.trim() || (fileName ? deckNameFromFilename(fileName) : '');
        if (!trimmedName) {
          setError('Введите название новой стопки.');
          setImporting(false);
          return;
        }
        const created = await api.createDeck({ name: trimmedName });
        deckId = created.deck.id;
        deckName = created.deck.name;
      } else {
        deckId = Number(targetDeckValue);
        deckName = decks.find((d) => d.id === deckId)?.name ?? 'Стопка';
      }

      const summary = await api.importCsv(deckId, {
        csvText,
        delimiter: delimiterMode === 'auto' ? preview.detectedDelimiter : delimiterMode,
        hasHeader,
        frontCol,
        backCol,
        noteCol,
        skipDuplicates,
      });

      setResult({ summary, deckId, deckName });
      await onImported(deckId);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Не удалось импортировать карточки.');
    } finally {
      setImporting(false);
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
      aria-labelledby="csv-modal-title"
    >
      <div
        className="animate-fade-up flex max-h-[92dvh] w-full max-w-2xl flex-col overflow-hidden rounded-t-3xl sm:rounded-2xl"
        style={{
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-subtle)',
          boxShadow: 'var(--shadow-modal)',
        }}
      >
        {/* Header */}
        <div
          className="flex shrink-0 items-center justify-between px-5 py-4 sm:px-6"
          style={{ borderBottom: '1px solid var(--border-subtle)' }}
        >
          <div>
            <h2
              id="csv-modal-title"
              className="text-lg font-semibold tracking-[-0.02em]"
              style={{ color: 'var(--ink-primary)' }}
            >
              Импорт карточек из CSV
            </h2>
            <p className="mt-0.5 text-xs" style={{ color: 'var(--ink-muted)' }}>
              Поддерживаются запятая, точка с запятой и табуляция (UTF-8)
            </p>
          </div>
          <button type="button" onClick={onClose} className="wp-btn-icon" aria-label="Закрыть">
            <X className="h-5 w-5" strokeWidth={1.75} />
          </button>
        </div>

        {/* Scrollable Body */}
        <div className="flex-1 overflow-y-auto px-5 py-5 sm:px-6">
          {result ? (
            /* Import Result Summary */
            <div className="py-6 text-center">
              <div
                className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl"
                style={{
                  backgroundColor: 'var(--rate-3-bg)',
                  border: '1px solid var(--rate-3-border)',
                  color: 'var(--rate-3-ink)',
                }}
              >
                <Check className="h-5 w-5" strokeWidth={2} />
              </div>
              <h3
                className="mt-4 text-lg font-semibold tracking-[-0.02em]"
                style={{ color: 'var(--ink-primary)' }}
              >
                Импорт завершён
              </h3>
              <p className="mt-1 text-sm" style={{ color: 'var(--ink-secondary)' }}>
                Стопка «{result.deckName}» обновлена
              </p>

              <div
                className="mx-auto mt-5 grid max-w-sm grid-cols-2 gap-2.5 rounded-2xl p-3.5"
                style={{
                  backgroundColor: 'var(--bg-surface-subtle)',
                  border: '1px solid var(--border-subtle)',
                }}
              >
                <div>
                  <div className="text-[11px]" style={{ color: 'var(--ink-muted)' }}>
                    Добавлено
                  </div>
                  <div
                    className="mt-0.5 text-xl font-semibold tabular-nums"
                    style={{ color: 'var(--ink-primary)' }}
                  >
                    {result.summary.imported}
                  </div>
                </div>
                <div>
                  <div className="text-[11px]" style={{ color: 'var(--ink-muted)' }}>
                    Пропущено
                  </div>
                  <div
                    className="mt-0.5 text-xl font-semibold tabular-nums"
                    style={{ color: 'var(--ink-secondary)' }}
                  >
                    {result.summary.skipped}
                  </div>
                </div>
              </div>

              {result.summary.errors.length > 0 && (
                <div
                  className="mx-auto mt-4 max-w-md rounded-xl p-3 text-left text-xs"
                  style={{
                    backgroundColor: 'var(--rate-2-bg)',
                    border: '1px solid var(--rate-2-border)',
                    color: 'var(--rate-2-ink)',
                  }}
                >
                  <div className="font-medium">Замечания ({result.summary.errors.length}):</div>
                  <ul className="mt-1 list-disc space-y-0.5 pl-4">
                    {result.summary.errors.slice(0, 5).map((msg, i) => (
                      <li key={i}>{msg}</li>
                    ))}
                  </ul>
                </div>
              )}

              <div className="mt-7 flex flex-col gap-2.5 sm:flex-row sm:justify-center">
                {onStartStudy && result.summary.imported > 0 && (
                  <button
                    type="button"
                    onClick={() => {
                      onClose();
                      onStartStudy(result.deckId);
                    }}
                    className="wp-btn-primary"
                  >
                    Начать учить
                  </button>
                )}
                <button type="button" onClick={onClose} className="wp-btn-secondary">
                  Готово
                </button>
              </div>
            </div>
          ) : (
            <div className="space-y-5">
              {/* Target Deck Selection */}
              <div className="grid gap-3 sm:grid-cols-2">
                <div>
                  <label
                    htmlFor="csv-target-deck"
                    className="mb-1.5 block text-xs font-medium"
                    style={{ color: 'var(--ink-secondary)' }}
                  >
                    Куда импортировать
                  </label>
                  <select
                    id="csv-target-deck"
                    value={targetDeckValue}
                    onChange={(e) => setTargetDeckValue(e.target.value)}
                    className="wp-input"
                  >
                    {decks.map((d) => (
                      <option key={d.id} value={String(d.id)}>
                        {d.name} ({d.totalCards})
                      </option>
                    ))}
                    <option value={CREATE_NEW_DECK}>+ Создать новую стопку</option>
                  </select>
                </div>

                {targetDeckValue === CREATE_NEW_DECK && (
                  <div>
                    <label
                      htmlFor="csv-new-deck-name"
                      className="mb-1.5 block text-xs font-medium"
                      style={{ color: 'var(--ink-secondary)' }}
                    >
                      Название новой стопки
                    </label>
                    <input
                      id="csv-new-deck-name"
                      type="text"
                      value={newDeckName}
                      onChange={(e) => setNewDeckName(e.target.value)}
                      placeholder="Например, Английский C1"
                      className="wp-input"
                    />
                  </div>
                )}
              </div>

              {/* Source Tabs + Sample Download */}
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div
                  className="inline-grid grid-cols-2 rounded-xl p-1"
                  style={{
                    backgroundColor: 'var(--bg-canvas)',
                    border: '1px solid var(--border-subtle)',
                  }}
                >
                  <button
                    type="button"
                    onClick={() => setInputTab('file')}
                    className="flex min-h-[38px] items-center gap-1.5 rounded-lg px-3 text-xs font-medium transition-all cursor-pointer"
                    style={
                      inputTab === 'file'
                        ? {
                            backgroundColor: 'var(--bg-surface)',
                            color: 'var(--ink-primary)',
                            boxShadow: '0 1px 2px rgba(0, 0, 0, 0.06)',
                          }
                        : { color: 'var(--ink-muted)' }
                    }
                  >
                    <Upload className="h-3.5 w-3.5" />
                    <span>Файл CSV</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => setInputTab('paste')}
                    className="flex min-h-[38px] items-center gap-1.5 rounded-lg px-3 text-xs font-medium transition-all cursor-pointer"
                    style={
                      inputTab === 'paste'
                        ? {
                            backgroundColor: 'var(--bg-surface)',
                            color: 'var(--ink-primary)',
                            boxShadow: '0 1px 2px rgba(0, 0, 0, 0.06)',
                          }
                        : { color: 'var(--ink-muted)' }
                    }
                  >
                    <FileText className="h-3.5 w-3.5" />
                    <span>Вставить текст</span>
                  </button>
                </div>

                <button
                  type="button"
                  onClick={downloadSampleCsv}
                  className="inline-flex min-h-[40px] items-center gap-1.5 rounded-lg px-2 text-xs font-medium transition-opacity hover:opacity-75 cursor-pointer"
                  style={{ color: 'var(--ink-secondary)' }}
                >
                  <Download className="h-3.5 w-3.5" />
                  <span>Скачать пример CSV</span>
                </button>
              </div>

              {/* File Picker / Drag-and-Drop OR Paste Textarea */}
              {inputTab === 'file' ? (
                <div
                  onDragOver={(e) => {
                    e.preventDefault();
                    setIsDragging(true);
                  }}
                  onDragLeave={() => setIsDragging(false)}
                  onDrop={handleDrop}
                  onClick={() => fileInputRef.current?.click()}
                  role="button"
                  tabIndex={0}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault();
                      fileInputRef.current?.click();
                    }
                  }}
                  className="flex flex-col items-center justify-center rounded-2xl px-5 py-8 text-center transition-colors cursor-pointer"
                  style={{
                    backgroundColor: isDragging ? 'var(--bg-hover)' : 'var(--bg-surface-subtle)',
                    border: `1.5px dashed ${isDragging ? 'var(--ink-secondary)' : 'var(--border-strong)'}`,
                  }}
                >
                  <input
                    ref={fileInputRef}
                    type="file"
                    accept=".csv,text/csv,text/plain"
                    onChange={handleFileChange}
                    className="sr-only"
                  />
                  <div
                    className="flex h-11 w-11 items-center justify-center rounded-xl"
                    style={{
                      backgroundColor: 'var(--bg-surface)',
                      border: '1px solid var(--border-subtle)',
                      color: 'var(--ink-secondary)',
                    }}
                  >
                    <FileSpreadsheet className="h-5 w-5" strokeWidth={1.75} />
                  </div>
                  {fileName ? (
                    <>
                      <p className="mt-3 text-sm font-medium" style={{ color: 'var(--ink-primary)' }}>
                        {fileName}
                      </p>
                      <p className="mt-0.5 text-xs" style={{ color: 'var(--ink-muted)' }}>
                        Нажмите, чтобы выбрать другой файл
                      </p>
                    </>
                  ) : (
                    <>
                      <p className="mt-3 text-sm font-medium" style={{ color: 'var(--ink-primary)' }}>
                        Выберите файл CSV или перетащите его сюда
                      </p>
                      <p className="mt-1 text-xs" style={{ color: 'var(--ink-muted)' }}>
                        На iPhone открывается приложение «Файлы» и iCloud Drive
                      </p>
                    </>
                  )}
                </div>
              ) : (
                <div>
                  <textarea
                    rows={5}
                    value={csvText}
                    onChange={(e) => {
                      setFileName(null);
                      setCsvText(e.target.value);
                    }}
                    placeholder={'ephemeral,мимолётный,Ephemeral beauty\nresilient,устойчивый,A resilient system'}
                    className="wp-input font-mono text-[15px]"
                  />
                </div>
              )}

              {/* Preview & Column Mapping */}
              {previewLoading && (
                <div className="flex items-center gap-2 text-xs" style={{ color: 'var(--ink-muted)' }}>
                  <Loader2 className="h-4 w-4 animate-spin" />
                  <span>Анализируем структуру CSV…</span>
                </div>
              )}

              {preview && (
                <div className="animate-fade-up space-y-4">
                  {/* Delimiter & Checkboxes */}
                  <div
                    className="rounded-2xl p-4 space-y-3.5"
                    style={{
                      backgroundColor: 'var(--bg-surface-subtle)',
                      border: '1px solid var(--border-subtle)',
                    }}
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="text-xs font-medium" style={{ color: 'var(--ink-secondary)' }}>
                        Разделитель{' '}
                        {delimiterMode === 'auto' && (
                          <span style={{ color: 'var(--ink-muted)' }}>
                            (определён: {delimiterLabel(preview.detectedDelimiter)})
                          </span>
                        )}
                      </span>
                      <div className="flex flex-wrap gap-1">
                        {(
                          [
                            { id: 'auto', label: 'Авто' },
                            { id: ',', label: ',' },
                            { id: ';', label: ';' },
                            { id: '\t', label: 'Tab' },
                          ] as const
                        ).map((opt) => (
                          <button
                            key={opt.id}
                            type="button"
                            onClick={() => setDelimiterMode(opt.id)}
                            className="min-h-[34px] rounded-lg px-2.5 text-xs font-medium transition-colors cursor-pointer"
                            style={
                              delimiterMode === opt.id
                                ? {
                                    backgroundColor: 'var(--accent-bg)',
                                    color: 'var(--accent-ink)',
                                  }
                                : {
                                    backgroundColor: 'var(--bg-surface)',
                                    color: 'var(--ink-secondary)',
                                    border: '1px solid var(--border-subtle)',
                                  }
                            }
                          >
                            {opt.label}
                          </button>
                        ))}
                      </div>
                    </div>

                    <div className="flex flex-wrap gap-x-5 gap-y-2 pt-1">
                      <label className="flex min-h-[36px] items-center gap-2 text-xs cursor-pointer" style={{ color: 'var(--ink-primary)' }}>
                        <input
                          type="checkbox"
                          checked={hasHeader}
                          onChange={(e) => setHasHeader(e.target.checked)}
                          className="h-4 w-4 rounded accent-[var(--accent-bg)]"
                        />
                        <span>Первая строка — заголовки</span>
                      </label>
                      <label className="flex min-h-[36px] items-center gap-2 text-xs cursor-pointer" style={{ color: 'var(--ink-primary)' }}>
                        <input
                          type="checkbox"
                          checked={skipDuplicates}
                          onChange={(e) => setSkipDuplicates(e.target.checked)}
                          className="h-4 w-4 rounded accent-[var(--accent-bg)]"
                        />
                        <span>Пропускать дубликаты</span>
                      </label>
                    </div>
                  </div>

                  {/* Column Mapping */}
                  {columnOptions.length >= 2 && (
                    <div className="grid gap-3 sm:grid-cols-3">
                      <div>
                        <label
                          htmlFor="csv-col-front"
                          className="mb-1.5 block text-xs font-medium"
                          style={{ color: 'var(--ink-secondary)' }}
                        >
                          Лицевая сторона
                        </label>
                        <select
                          id="csv-col-front"
                          value={frontCol}
                          onChange={(e) => setFrontCol(Number(e.target.value))}
                          className="wp-input"
                        >
                          {columnOptions.map((c) => (
                            <option key={c.index} value={c.index}>
                              {c.label}
                            </option>
                          ))}
                        </select>
                      </div>

                      <div>
                        <label
                          htmlFor="csv-col-back"
                          className="mb-1.5 block text-xs font-medium"
                          style={{ color: 'var(--ink-secondary)' }}
                        >
                          Обратная сторона
                        </label>
                        <select
                          id="csv-col-back"
                          value={backCol}
                          onChange={(e) => setBackCol(Number(e.target.value))}
                          className="wp-input"
                        >
                          {columnOptions.map((c) => (
                            <option key={c.index} value={c.index}>
                              {c.label}
                            </option>
                          ))}
                        </select>
                      </div>

                      <div>
                        <label
                          htmlFor="csv-col-note"
                          className="mb-1.5 block text-xs font-medium"
                          style={{ color: 'var(--ink-secondary)' }}
                        >
                          Заметка / пример
                        </label>
                        <select
                          id="csv-col-note"
                          value={noteCol === null ? 'none' : String(noteCol)}
                          onChange={(e) =>
                            setNoteCol(e.target.value === 'none' ? null : Number(e.target.value))
                          }
                          className="wp-input"
                        >
                          <option value="none">Не использовать</option>
                          {columnOptions.map((c) => (
                            <option key={c.index} value={String(c.index)}>
                              {c.label}
                            </option>
                          ))}
                        </select>
                      </div>
                    </div>
                  )}

                  {/* Compact Preview Table */}
                  {previewCards.length > 0 && (
                    <div>
                      <div className="mb-2 flex items-center justify-between text-xs" style={{ color: 'var(--ink-muted)' }}>
                        <span>Предпросмотр (первые {previewCards.length})</span>
                        <span className="tabular-nums">Всего к импорту: {formatRowCount(estimatedImportRows)}</span>
                      </div>
                      <div
                        className="overflow-x-auto rounded-xl"
                        style={{ border: '1px solid var(--border-subtle)' }}
                      >
                        <table className="w-full border-collapse text-left text-xs">
                          <thead>
                            <tr
                              style={{
                                backgroundColor: 'var(--bg-surface-subtle)',
                                borderBottom: '1px solid var(--border-subtle)',
                                color: 'var(--ink-muted)',
                              }}
                            >
                              <th className="px-3 py-2 font-medium">Лицевая</th>
                              <th className="px-3 py-2 font-medium">Обратная</th>
                              {noteCol !== null && <th className="px-3 py-2 font-medium">Заметка</th>}
                            </tr>
                          </thead>
                          <tbody>
                            {previewCards.map((row, idx) => (
                              <tr
                                key={idx}
                                style={{
                                  borderTop: idx > 0 ? '1px solid var(--border-subtle)' : undefined,
                                }}
                              >
                                <td className="max-w-[180px] truncate px-3 py-2 font-medium" style={{ color: 'var(--ink-primary)' }}>
                                  {row.front || <span style={{ color: 'var(--ink-muted)' }}>—</span>}
                                </td>
                                <td className="max-w-[200px] truncate px-3 py-2" style={{ color: 'var(--ink-secondary)' }}>
                                  {row.back || <span style={{ color: 'var(--ink-muted)' }}>—</span>}
                                </td>
                                {noteCol !== null && (
                                  <td className="max-w-[180px] truncate px-3 py-2" style={{ color: 'var(--ink-muted)' }}>
                                    {row.note || '—'}
                                  </td>
                                )}
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                    </div>
                  )}
                </div>
              )}

              {error && (
                <div
                  role="alert"
                  className="rounded-xl px-3.5 py-2.5 text-xs leading-relaxed"
                  style={{
                    backgroundColor: 'var(--rate-1-bg)',
                    border: '1px solid var(--rate-1-border)',
                    color: 'var(--rate-1-ink)',
                  }}
                >
                  {error}
                </div>
              )}
            </div>
          )}
        </div>

        {/* Sticky Footer Actions */}
        {!result && (
          <div
            className="flex shrink-0 items-center justify-end gap-2 px-5 py-4 pb-safe-4 sm:px-6 sm:pb-4"
            style={{ borderTop: '1px solid var(--border-subtle)' }}
          >
            <button type="button" onClick={onClose} className="wp-btn-secondary text-sm">
              Отмена
            </button>
            <button
              type="button"
              disabled={importing || !preview || estimatedImportRows === 0}
              onClick={handleImport}
              className="wp-btn-primary text-sm"
            >
              {importing && <Loader2 className="h-4 w-4 animate-spin" />}
              <span>
                {preview && estimatedImportRows > 0
                  ? `Импортировать (${formatRowCount(estimatedImportRows)})`
                  : 'Импортировать'}
              </span>
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
