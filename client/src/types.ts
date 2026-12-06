export type ThemeMode = 'light' | 'dark';

export interface User {
  id: number;
  email: string;
  name: string;
  createdAt: string;
}

export interface DeckSummary {
  id: number;
  name: string;
  description: string;
  createdAt: string;
  updatedAt: string;
  totalCards: number;
  dueCount: number;
  newCount: number;
  learningCount: number;
  reviewDueCount: number;
  masteredCount: number;
}

export type CardState = 'new' | 'learning' | 'review' | 'relearning';

export interface CardItem {
  id: number;
  deckId: number;
  front: string;
  back: string;
  note: string;
  state: CardState;
  stability: number;
  difficulty: number;
  reps: number;
  lapses: number;
  dueAt: string;
  lastReviewAt: string | null;
  createdAt: string;
}

export type Rating = 1 | 2 | 3;

export interface RatingPreview {
  intervalLabel: string;
  nextState: string;
}

export interface StudyCard extends CardItem {
  retrievability: number | null;
  previews: {
    1: RatingPreview;
    2: RatingPreview;
    3: RatingPreview;
  };
}

export interface StudyQueueResponse {
  deck: DeckSummary;
  card: StudyCard | null;
  remaining: {
    total: number;
    newCount: number;
    learningCount: number;
    reviewCount: number;
  };
  nextDueAt: string | null;
}

export interface ReviewResponse {
  card: CardItem;
  intervalLabel: string;
  nextDueAt: string;
}

export interface UserStats {
  reviewedToday: number;
  correctToday: number;
  retentionRateToday: number | null;
  streakDays: number;
  totalCards: number;
  totalDue: number;
  masteredCards: number;
}

export type CsvDelimiter = ',' | ';' | '\t';

export interface CsvPreviewResponse {
  detectedDelimiter: CsvDelimiter;
  rows: string[][];
  totalRows: number;
  suggestedHasHeader: boolean;
  suggestedMapping: {
    frontCol: number;
    backCol: number;
    noteCol: number | null;
  };
}

export interface CsvImportResponse {
  imported: number;
  skipped: number;
  errors: string[];
  totalRows: number;
}
