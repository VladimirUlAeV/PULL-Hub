import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Events } from "@wailsio/runtime";
import * as Scheduler from "../../bindings/Hub/internal/usecases/scheduler";
import type {
  DownloadRequest,
  DownloadState,
} from "../../bindings/Hub/internal/entities/models";
import { extractError } from "../utils/errors";
import {
  applyProgressUpdate,
  computeDownloadsBadge,
  isAutoRemovedState,
  mergeIncomingState,
  sortStatesFifo,
  type DownloadProgress,
  type DownloadsBadgeState,
} from "../utils/downloads";

export type { DownloadProgress, DownloadsBadgeState };

const EVENT_DOWNLOAD_STATE = "download:state";
const EVENT_DOWNLOAD_PROGRESS = "download:progress";

interface DownloadsActionsValue {
  refresh: () => Promise<void>;
  startDownload: (req: DownloadRequest) => Promise<void>;
  stopDownload: (stateID: string, fileID?: string) => Promise<void>;
  resumeDownload: (stateID: string, fileID?: string) => Promise<void>;
  cancelDownload: (stateID: string, fileID?: string) => Promise<void>;
  dismissDownload: (stateID: string) => void;
}

interface DownloadsStateValue {
  states: DownloadState[];
  loading: boolean;
  error: string | null;
}

interface DownloadsContextValue
  extends DownloadsStateValue,
    DownloadsActionsValue {}

const DownloadsStateContext = createContext<DownloadsStateValue | null>(null);
const DownloadsActionsContext = createContext<DownloadsActionsValue | null>(
  null
);
const DownloadsBadgeContext = createContext<DownloadsBadgeState | null>(null);

function unwrapEventData<T>(event: unknown): T | null {
  if (!event || typeof event !== "object") return null;
  const payload = "data" in event ? (event as { data?: unknown }).data : event;
  const value = Array.isArray(payload) ? payload[0] : payload;
  return value && typeof value === "object" ? (value as T) : null;
}

export function DownloadsProvider({ children }: { children: ReactNode }) {
  const [states, setStates] = useState<DownloadState[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    try {
      const list = await Scheduler.Get();
      const active = (list ?? []).filter((st) => !isAutoRemovedState(st.status));
      setStates(sortStatesFifo(active));
      setError(null);
    } catch (err) {
      setError(extractError(err, "Не удалось загрузить список закачек"));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refresh();

    const offState = Events.On(EVENT_DOWNLOAD_STATE, (event: unknown) => {
      const incoming = unwrapEventData<DownloadState>(event);
      if (!incoming?.id) return;

      setStates((prev) => {
        if (isAutoRemovedState(incoming.status)) {
          return prev.filter((st) => st.id !== incoming.id);
        }

        const idx = prev.findIndex((st) => st.id === incoming.id);
        if (idx === -1) {
          return sortStatesFifo([...prev, incoming]);
        }

        const next = [...prev];
        next[idx] = mergeIncomingState(prev[idx], incoming);
        return next;
      });
    });

    const offProgress = Events.On(EVENT_DOWNLOAD_PROGRESS, (event: unknown) => {
      const payload = unwrapEventData<DownloadProgress>(event);
      if (!payload?.stateid || !payload?.fileid) return;

      setStates((prev) => applyProgressUpdate(prev, payload));
    });

    return () => {
      offState();
      offProgress();
    };
  }, [refresh]);

  const startDownload = useCallback(async (req: DownloadRequest) => {
    await Scheduler.Start(req);
  }, []);

  const stopDownload = useCallback(async (stateID: string, fileID = "") => {
    await Scheduler.Stop(stateID, fileID);
  }, []);

  const resumeDownload = useCallback(async (stateID: string, fileID = "") => {
    await Scheduler.Resume(stateID, fileID);
  }, []);

  const cancelDownload = useCallback(async (stateID: string, fileID = "") => {
    await Scheduler.Cancel(stateID, fileID);
  }, []);

  const dismissDownload = useCallback((stateID: string) => {
    setStates((prev) => prev.filter((st) => st.id !== stateID));
  }, []);

  const actionsValue = useMemo<DownloadsActionsValue>(
    () => ({
      refresh,
      startDownload,
      stopDownload,
      resumeDownload,
      cancelDownload,
      dismissDownload,
    }),
    [
      refresh,
      startDownload,
      stopDownload,
      resumeDownload,
      cancelDownload,
      dismissDownload,
    ]
  );

  const stateValue = useMemo<DownloadsStateValue>(
    () => ({
      states,
      loading,
      error,
    }),
    [states, loading, error]
  );

  const badgeRef = useRef<DownloadsBadgeState>({
    activeCount: 0,
    allCompleted: false,
  });

  const badgeValue = useMemo<DownloadsBadgeState>(() => {
    const next = computeDownloadsBadge(states);
    const prev = badgeRef.current;
    if (
      prev.activeCount === next.activeCount &&
      prev.allCompleted === next.allCompleted
    ) {
      return prev;
    }
    badgeRef.current = next;
    return next;
  }, [states]);

  return (
    <DownloadsActionsContext.Provider value={actionsValue}>
      <DownloadsBadgeContext.Provider value={badgeValue}>
        <DownloadsStateContext.Provider value={stateValue}>
          {children}
        </DownloadsStateContext.Provider>
      </DownloadsBadgeContext.Provider>
    </DownloadsActionsContext.Provider>
  );
}

export function useDownloadActions(): DownloadsActionsValue {
  const ctx = useContext(DownloadsActionsContext);
  if (!ctx) {
    throw new Error("useDownloadActions must be used within DownloadsProvider");
  }
  return ctx;
}

export function useDownloadsBadge(): DownloadsBadgeState {
  const ctx = useContext(DownloadsBadgeContext);
  if (!ctx) {
    throw new Error("useDownloadsBadge must be used within DownloadsProvider");
  }
  return ctx;
}

export function useDownloads(): DownloadsContextValue {
  const state = useContext(DownloadsStateContext);
  const actions = useContext(DownloadsActionsContext);
  if (!state || !actions) {
    throw new Error("useDownloads must be used within DownloadsProvider");
  }
  return useMemo(() => ({ ...state, ...actions }), [state, actions]);
}