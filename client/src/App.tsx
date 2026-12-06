import { useCallback, useEffect, useState } from 'react';
import { api, ApiError } from './api';
import { AuthScreen } from './components/AuthScreen';
import { CsvImportModal } from './components/CsvImportModal';
import { DeckDetailModal } from './components/DeckDetailModal';
import { DeckList } from './components/DeckList';
import { BrandMark, Header } from './components/Header';
import { MethodModal } from './components/MethodModal';
import { StudyView } from './components/StudyView';
import { useTheme } from './hooks/useTheme';
import type { DeckSummary, User, UserStats } from './types';

export function App() {
  const { theme, toggleTheme } = useTheme();

  const [authChecked, setAuthChecked] = useState(false);
  const [user, setUser] = useState<User | null>(null);

  const [decks, setDecks] = useState<DeckSummary[]>([]);
  const [stats, setStats] = useState<UserStats | null>(null);
  const [loadingData, setLoadingData] = useState(false);

  const [activeStudyDeckId, setActiveStudyDeckId] = useState<number | null>(null);
  const [studyReloadKey, setStudyReloadKey] = useState(0);

  const [detailDeck, setDetailDeck] = useState<DeckSummary | null>(null);
  const [csvModalState, setCsvModalState] = useState<{ open: boolean; deckId: number | null }>({
    open: false,
    deckId: null,
  });
  const [showMethodModal, setShowMethodModal] = useState(false);

  const loadDashboard = useCallback(async () => {
    setLoadingData(true);
    try {
      const [decksRes, statsRes] = await Promise.all([api.getDecks(), api.getStats()]);
      setDecks(decksRes.decks);
      setStats(statsRes);
      return decksRes.decks;
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        setUser(null);
        setActiveStudyDeckId(null);
      }
      return null;
    } finally {
      setLoadingData(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    api
      .me()
      .then((res) => {
        if (!active) return;
        setUser(res.user);
      })
      .catch(() => {
        if (!active) return;
        setUser(null);
      })
      .finally(() => {
        if (active) setAuthChecked(true);
      });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (user) {
      void loadDashboard();
    } else {
      setDecks([]);
      setStats(null);
      setActiveStudyDeckId(null);
      setDetailDeck(null);
      setCsvModalState({ open: false, deckId: null });
    }
  }, [user, loadDashboard]);

  const handleLogout = async () => {
    try {
      await api.logout();
    } catch {
      // ignore network error on logout
    }
    setUser(null);
  };

  const activeStudyDeck =
    activeStudyDeckId !== null ? decks.find((d) => d.id === activeStudyDeckId) ?? null : null;

  if (!authChecked) {
    return (
      <div className="flex min-h-[100dvh] flex-col items-center justify-center pt-safe pb-safe">
        <div className="animate-pulse">
          <BrandMark size={40} />
        </div>
      </div>
    );
  }

  if (!user) {
    return (
      <>
        <AuthScreen
          theme={theme}
          onToggleTheme={toggleTheme}
          onOpenMethod={() => setShowMethodModal(true)}
          onSuccess={(authedUser) => setUser(authedUser)}
        />
        {showMethodModal && <MethodModal onClose={() => setShowMethodModal(false)} />}
      </>
    );
  }

  return (
    <div className="flex min-h-[100dvh] flex-col">
      <Header
        user={user}
        theme={theme}
        onToggleTheme={toggleTheme}
        onOpenMethod={() => setShowMethodModal(true)}
        onLogout={handleLogout}
        onGoHome={() => {
          setActiveStudyDeckId(null);
          void loadDashboard();
        }}
      />

      {activeStudyDeck ? (
        <StudyView
          key={`${activeStudyDeck.id}-${studyReloadKey}`}
          deck={activeStudyDeck}
          onBack={() => {
            setActiveStudyDeckId(null);
            void loadDashboard();
          }}
          onOpenDetail={(deck) => setDetailDeck(deck)}
          onOpenCsvImport={(deckId) => setCsvModalState({ open: true, deckId })}
          onSessionChange={() => {
            void loadDashboard();
          }}
        />
      ) : (
        <DeckList
          decks={decks}
          stats={stats}
          loading={loadingData}
          onSelectStudy={(deck) => setActiveStudyDeckId(deck.id)}
          onOpenDetail={(deck) => setDetailDeck(deck)}
          onOpenCsvImport={(deckId) => setCsvModalState({ open: true, deckId: deckId ?? null })}
          onRefresh={async () => {
            await loadDashboard();
          }}
        />
      )}

      {detailDeck && (
        <DeckDetailModal
          deck={detailDeck}
          onClose={() => setDetailDeck(null)}
          onOpenCsvImport={(deckId) => setCsvModalState({ open: true, deckId })}
          onDeckDeleted={async (deletedId) => {
            if (activeStudyDeckId === deletedId) {
              setActiveStudyDeckId(null);
            }
            await loadDashboard();
          }}
          onDataChanged={async () => {
            await loadDashboard();
            if (activeStudyDeckId === detailDeck.id) {
              setStudyReloadKey((k) => k + 1);
            }
          }}
        />
      )}

      {csvModalState.open && (
        <CsvImportModal
          decks={decks}
          initialDeckId={csvModalState.deckId}
          onClose={() => setCsvModalState({ open: false, deckId: null })}
          onImported={async (targetDeckId) => {
            await loadDashboard();
            if (activeStudyDeckId === targetDeckId) {
              setStudyReloadKey((k) => k + 1);
            }
          }}
          onStartStudy={(deckId) => {
            setActiveStudyDeckId(deckId);
            setStudyReloadKey((k) => k + 1);
          }}
        />
      )}

      {showMethodModal && <MethodModal onClose={() => setShowMethodModal(false)} />}
    </div>
  );
}

export default App;
