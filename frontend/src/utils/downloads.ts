import {
  DownloadStatus,
  type DownloadState,
} from "../../bindings/Hub/internal/entities/models";

export interface DownloadProgress {
  stateid: string;
  fileid: string;
  progress: number;
  speed: string;
}

export interface DownloadsBadgeState {
  activeCount: number;
  allCompleted: boolean;
}

export interface StatusMeta {
  label: string;
  tone: "active" | "queued" | "paused" | "error" | "warn" | "done";
}

export function clampProgress(value: number): number {
  if (!Number.isFinite(value)) return 0;
  return Math.max(0, Math.min(100, value));
}

export function isAutoRemovedState(status: DownloadStatus): boolean {
  return status === DownloadStatus.StatusCancelled;
}

export function sortStatesFifo(list: DownloadState[]): DownloadState[] {
  return [...list].sort((a, b) => {
    const ta = Date.parse(a.time);
    const tb = Date.parse(b.time);
    if (!Number.isNaN(ta) && !Number.isNaN(tb) && ta !== tb) {
      return ta - tb;
    }
    return a.id.localeCompare(b.id);
  });
}

export function mergeIncomingState(
  prev: DownloadState | undefined,
  incoming: DownloadState
): DownloadState {
  if (!prev?.items?.length || !incoming.items?.length) {
    return incoming;
  }

  const prevById = new Map(prev.items.map((item) => [item.id, item]));
  const mergedItems = incoming.items.map((item) => {
    const old = prevById.get(item.id);
    if (!old) return item;

    const keepProgress =
      item.progress === 0 &&
      old.progress > 0 &&
      (item.status === DownloadStatus.StatusDownloading ||
        item.status === DownloadStatus.StatusPaused ||
        (item.status === DownloadStatus.StatusQueued &&
          (old.status === DownloadStatus.StatusPaused ||
            old.status === DownloadStatus.StatusQueued)));

    const keepSpeed =
      item.status === DownloadStatus.StatusDownloading &&
      !item.speed &&
      Boolean(old.speed);

    if (!keepProgress && !keepSpeed) return item;

    return {
      ...item,
      progress: keepProgress ? old.progress : item.progress,
      speed: keepSpeed ? old.speed : item.speed,
    };
  });

  return { ...incoming, items: mergedItems };
}

export function applyProgressUpdate(
  prev: DownloadState[],
  payload: DownloadProgress
): DownloadState[] {
  const stateIdx = prev.findIndex((st) => st.id === payload.stateid);
  if (stateIdx === -1) return prev;

  const targetState = prev[stateIdx];
  const items = targetState.items;
  if (!items || items.length === 0) return prev;

  const itemIdx = items.findIndex((item) => item.id === payload.fileid);
  if (itemIdx === -1) return prev;

  const targetItem = items[itemIdx];
  if (
    targetItem.status !== DownloadStatus.StatusDownloading &&
    targetItem.status !== DownloadStatus.StatusQueued
  ) {
    return prev;
  }

  const nextProgress = clampProgress(payload.progress);
  const nextSpeed = payload.speed ?? "";

  if (targetItem.progress === nextProgress && targetItem.speed === nextSpeed) {
    return prev;
  }

  const nextItems = [...items];
  nextItems[itemIdx] = {
    ...targetItem,
    progress: nextProgress,
    speed: nextSpeed,
  };

  const nextStates = [...prev];
  nextStates[stateIdx] = {
    ...targetState,
    items: nextItems,
  };
  return nextStates;
}

export function computeDownloadsBadge(
  states: DownloadState[]
): DownloadsBadgeState {
  let activeCount = 0;
  for (const st of states) {
    if (st.status !== DownloadStatus.StatusCompleted) {
      activeCount++;
    }
  }
  return {
    activeCount,
    allCompleted: states.length > 0 && activeCount === 0,
  };
}

export function getFileStatusMeta(status: DownloadStatus): StatusMeta {
  switch (status) {
    case DownloadStatus.StatusDownloading:
      return { label: "Скачивается", tone: "active" };
    case DownloadStatus.StatusQueued:
      return { label: "В очереди", tone: "queued" };
    case DownloadStatus.StatusPaused:
      return { label: "На паузе", tone: "paused" };
    case DownloadStatus.StatusFailed:
      return { label: "Ошибка", tone: "error" };
    case DownloadStatus.StatusCompleted:
      return { label: "Завершено", tone: "done" };
    default:
      return { label: "Отменено", tone: "queued" };
  }
}

export function getGroupStatusMeta(state: DownloadState): StatusMeta {
  if (state.status === DownloadStatus.StatusFailed && state.completed > 0) {
    return { label: "Есть ошибки", tone: "warn" };
  }
  return getFileStatusMeta(state.status);
}

export function formatPercent(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return "0%";
  if (value >= 100) return "100%";
  return `${Math.round(value)}%`;
}

export function formatSource(raw: string): string {
  const trimmed = raw.trim();
  if (!trimmed) return "";
  if (!/^https?:\/\//i.test(trimmed)) {
    return trimmed.replace(/^www\./i, "").replace(/\/+$/, "");
  }
  try {
    return new URL(trimmed).hostname.replace(/^www\./i, "");
  } catch {
    return trimmed
      .replace(/^https?:\/\//i, "")
      .replace(/^www\./i, "")
      .replace(/\/.*$/, "");
  }
}