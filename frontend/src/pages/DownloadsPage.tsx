import {
  memo,
  useCallback,
  useRef,
  useState,
  type MouseEvent as ReactMouseEvent,
} from "react";
import "./DownloadsPage.css";
import { useDownloads } from "../context/DownloadsContext";
import { QUALITY_LABELS } from "../constants/media";
import { extractError } from "../utils/errors";
import {
  formatPercent,
  formatSource,
  getFileStatusMeta,
  getGroupStatusMeta,
  type StatusMeta,
} from "../utils/downloads";
import { useDismissable } from "../hooks/useDismissable";
import {
  CheckIcon,
  CloseIcon,
  DownloadArrowIcon,
  PauseIcon,
  PlayIcon,
  RetryIcon,
} from "../components/Icons";
import {
  DownloadStatus,
  type DownloadFile,
  type DownloadState,
} from "../../bindings/Hub/internal/entities/models";

const EMPTY_BUSY_MAP: Record<string, boolean> = {};

function stopBubble(e: ReactMouseEvent) {
  e.stopPropagation();
}

interface InlineProgressProps {
  progress: number;
  tone: StatusMeta["tone"];
}

function InlineProgress({ progress, tone }: InlineProgressProps) {
  return (
    <div className="dl-inline-progress">
      <span className="dl-inline-percent">{formatPercent(progress)}</span>
      <div className="dl-progress-track dl-progress-track--inline">
        <div
          className={`dl-progress-fill dl-progress-fill--${tone}`}
          style={{ width: `${Math.max(0, Math.min(100, progress))}%` }}
        />
      </div>
    </div>
  );
}

interface CardHeaderInfoProps {
  title: string;
  statusMeta: StatusMeta;
  sourceLabel: string;
  qualityLabel?: string;
  voice?: string;
  fileSubtitle?: string;
}

function CardHeaderInfo({
  title,
  statusMeta,
  sourceLabel,
  qualityLabel,
  voice,
  fileSubtitle,
}: CardHeaderInfoProps) {
  return (
    <div className="dl-card-info">
      <div className="dl-title-row">
        <h2 className="dl-title" title={title}>
          {title}
        </h2>
        <span className="dl-title-sep" aria-hidden="true">
          •
        </span>
        <span className={`dl-status-inline dl-status-inline--${statusMeta.tone}`}>
          {statusMeta.label}
        </span>
      </div>

      <div className="dl-meta">
        {sourceLabel && <span className="dl-meta-item">{sourceLabel}</span>}
        {qualityLabel && <span className="dl-meta-item">{qualityLabel}</span>}
        {voice && <span className="dl-meta-item">{voice}</span>}
        {fileSubtitle && (
          <span className="dl-meta-item dl-meta-item--file">{fileSubtitle}</span>
        )}
      </div>
    </div>
  );
}

interface CardActionsProps {
  canPause: boolean;
  canResume: boolean;
  canRetry: boolean;
  canCancel: boolean;
  cancelKey?: string;
  confirmingCancel?: boolean;
  cancelLabel?: string;
  busy: boolean;
  compact?: boolean;
  onPause: () => void;
  onResume: () => void;
  onCancel: () => void;
}

const CardActions = memo(function CardActions({
  canPause,
  canResume,
  canRetry,
  canCancel,
  cancelKey,
  confirmingCancel = false,
  cancelLabel = "Отменить",
  busy,
  compact = false,
  onPause,
  onResume,
  onCancel,
}: CardActionsProps) {
  const btnClass = `dl-icon-btn ${compact ? "dl-icon-btn--sm" : ""}`;

  return (
    <div className="dl-actions" onClick={stopBubble}>
      {canPause && (
        <button
          type="button"
          className={btnClass}
          onClick={onPause}
          disabled={busy}
          title="Пауза"
          aria-label="Пауза"
        >
          <PauseIcon />
        </button>
      )}

      {(canResume || canRetry) && (
        <button
          type="button"
          className={btnClass}
          onClick={onResume}
          disabled={busy}
          title={canResume ? "Продолжить" : "Повторить"}
          aria-label={canResume ? "Продолжить" : "Повторить"}
        >
          {canResume ? <PlayIcon /> : <RetryIcon />}
        </button>
      )}

      {canCancel && (
        <button
          type="button"
          data-cancel-key={cancelKey}
          className={`${btnClass} ${
            confirmingCancel ? "dl-icon-btn--confirm" : ""
          }`}
          onClick={onCancel}
          disabled={busy}
          title={confirmingCancel ? "Подтвердить отмену" : cancelLabel}
          aria-label={confirmingCancel ? "Подтвердить отмену" : cancelLabel}
        >
          {confirmingCancel ? <CheckIcon /> : <CloseIcon />}
        </button>
      )}
    </div>
  );
});

interface DownloadFileRowProps {
  stateId: string;
  file: DownloadFile;
  busy: boolean;
  confirmingCancel: boolean;
  onPause: (stateId: string, fileId?: string) => void;
  onResume: (stateId: string, fileId?: string) => void;
  onCancel: (
    key: string,
    isCompleted: boolean,
    stateId: string,
    fileId?: string
  ) => void;
}

const DownloadFileRow = memo(function DownloadFileRow({
  stateId,
  file,
  busy,
  confirmingCancel,
  onPause,
  onResume,
  onCancel,
}: DownloadFileRowProps) {
  const fileMeta = getFileStatusMeta(file.status);
  const fileKey = `${stateId}:${file.id}`;
  const isCompleted = file.status === DownloadStatus.StatusCompleted;
  const fileSpeed = file.speed?.trim() ?? "";
  const fileErr = file.err?.trim() ?? "";

  const showFileBar =
    file.status === DownloadStatus.StatusDownloading ||
    (file.status === DownloadStatus.StatusPaused && file.progress > 0);

  const canFilePause =
    file.status === DownloadStatus.StatusDownloading ||
    file.status === DownloadStatus.StatusQueued;
  const canFileResume = file.status === DownloadStatus.StatusPaused;
  const canFileRetry = file.status === DownloadStatus.StatusFailed;

  const handlePause = useCallback(
    () => onPause(stateId, file.id),
    [onPause, stateId, file.id]
  );
  const handleResume = useCallback(
    () => onResume(stateId, file.id),
    [onResume, stateId, file.id]
  );
  const handleCancel = useCallback(
    () => onCancel(fileKey, false, stateId, file.id),
    [onCancel, fileKey, stateId, file.id]
  );

  return (
    <div className="dl-file-row">
      <div className="dl-file-line">
        <div className="dl-file-left">
          <span
            className={`dl-dot dl-dot--${fileMeta.tone}`}
            aria-hidden="true"
          />
          <span className="dl-file-name" title={file.info.filename}>
            {file.info.filename}
          </span>

          {showFileBar && (
            <InlineProgress progress={file.progress} tone={fileMeta.tone} />
          )}
        </div>

        <div className="dl-file-right">
          {file.status === DownloadStatus.StatusDownloading ? (
            fileSpeed && <span className="dl-file-speed">{fileSpeed}</span>
          ) : (
            <span className={`dl-file-status dl-file-status--${fileMeta.tone}`}>
              {fileMeta.label}
            </span>
          )}

          {isCompleted ? (
            <span className="dl-done-mark" aria-label="Завершено">
              <CheckIcon />
            </span>
          ) : (
            <CardActions
              compact
              canPause={canFilePause}
              canResume={canFileResume}
              canRetry={canFileRetry}
              canCancel
              cancelKey={fileKey}
              confirmingCancel={confirmingCancel}
              busy={busy}
              onPause={handlePause}
              onResume={handleResume}
              onCancel={handleCancel}
            />
          )}
        </div>
      </div>

      {file.status === DownloadStatus.StatusFailed && fileErr && (
        <p className="dl-error-text" title={fileErr}>
          {fileErr}
        </p>
      )}
    </div>
  );
});

interface DownloadSingleCardProps {
  state: DownloadState;
  busy: boolean;
  confirmingCancel: boolean;
  onPause: (stateId: string, fileId?: string) => void;
  onResume: (stateId: string, fileId?: string) => void;
  onCancel: (
    key: string,
    isCompleted: boolean,
    stateId: string,
    fileId?: string
  ) => void;
}

const DownloadSingleCard = memo(function DownloadSingleCard({
  state,
  busy,
  confirmingCancel,
  onPause,
  onResume,
  onCancel,
}: DownloadSingleCardProps) {
  const file = state.items?.[0];
  const status = file ? file.status : state.status;
  const statusMeta = getFileStatusMeta(status);
  const isCompleted = status === DownloadStatus.StatusCompleted;
  const progress = file ? file.progress : 0;
  const speed = file?.speed?.trim() ?? "";
  const fileErr = file?.err?.trim() ?? "";
  const fileSubtitle =
    file?.info.filename && file.info.filename !== state.info.title
      ? file.info.filename
      : undefined;

  const showProgress =
    status === DownloadStatus.StatusDownloading ||
    (status === DownloadStatus.StatusPaused && progress > 0);

  const canPause =
    status === DownloadStatus.StatusDownloading ||
    status === DownloadStatus.StatusQueued;
  const canResume = status === DownloadStatus.StatusPaused;
  const canRetry = status === DownloadStatus.StatusFailed;

  const handlePause = useCallback(() => onPause(state.id), [onPause, state.id]);
  const handleResume = useCallback(
    () => onResume(state.id),
    [onResume, state.id]
  );
  const handleCancel = useCallback(
    () => onCancel(state.id, isCompleted, state.id),
    [onCancel, state.id, isCompleted]
  );

  return (
    <article className="dl-card dl-card--single">
      <div className="dl-card-head">
        <CardHeaderInfo
          title={state.info.title}
          statusMeta={statusMeta}
          sourceLabel={formatSource(state.info.source)}
          qualityLabel={QUALITY_LABELS[state.info.quality]}
          voice={state.info.meta?.voice}
          fileSubtitle={fileSubtitle}
        />

        <div className="dl-single-right">
          {showProgress && (
            <InlineProgress progress={progress} tone={statusMeta.tone} />
          )}

          {status === DownloadStatus.StatusDownloading && speed && (
            <span className="dl-file-speed">{speed}</span>
          )}

          <CardActions
            canPause={canPause}
            canResume={canResume}
            canRetry={canRetry}
            canCancel
            cancelKey={state.id}
            confirmingCancel={!isCompleted && confirmingCancel}
            cancelLabel={isCompleted ? "Убрать из списка" : "Отменить"}
            busy={busy}
            onPause={handlePause}
            onResume={handleResume}
            onCancel={handleCancel}
          />
        </div>
      </div>

      {status === DownloadStatus.StatusFailed && fileErr && (
        <p className="dl-error-text" title={fileErr}>
          {fileErr}
        </p>
      )}
    </article>
  );
});

interface DownloadGroupCardProps {
  state: DownloadState;
  isExpanded: boolean;
  stateBusy: boolean;
  fileBusyKeys: Record<string, boolean>;
  confirmCancelKey: string | null;
  onToggleExpand: (stateId: string) => void;
  onPause: (stateId: string, fileId?: string) => void;
  onResume: (stateId: string, fileId?: string) => void;
  onCancel: (
    key: string,
    isCompleted: boolean,
    stateId: string,
    fileId?: string
  ) => void;
}

const DownloadGroupCard = memo(function DownloadGroupCard({
  state,
  isExpanded,
  stateBusy,
  fileBusyKeys,
  confirmCancelKey,
  onToggleExpand,
  onPause,
  onResume,
  onCancel,
}: DownloadGroupCardProps) {
  const items = state.items ?? [];
  const isGroupCompleted = state.status === DownloadStatus.StatusCompleted;
  const groupMeta = getGroupStatusMeta(state);
  const totalCount = state.total > 0 ? state.total : items.length;

  const hasActive = items.some(
    (f) =>
      f.status === DownloadStatus.StatusDownloading ||
      f.status === DownloadStatus.StatusQueued
  );
  const hasPaused = items.some((f) => f.status === DownloadStatus.StatusPaused);
  const hasFailed = items.some((f) => f.status === DownloadStatus.StatusFailed);

  const handlePause = useCallback(() => onPause(state.id), [onPause, state.id]);
  const handleResume = useCallback(
    () => onResume(state.id),
    [onResume, state.id]
  );
  const handleCancel = useCallback(
    () => onCancel(state.id, isGroupCompleted, state.id),
    [onCancel, state.id, isGroupCompleted]
  );

  return (
    <article
      className={`dl-card dl-card--group ${
        isExpanded ? "dl-card--expanded" : ""
      }`}
    >
      <div
        className="dl-card-head dl-card-head--clickable"
        role="button"
        tabIndex={0}
        aria-expanded={isExpanded}
        onClick={() => onToggleExpand(state.id)}
        onKeyDown={(e) => {
          if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            onToggleExpand(state.id);
          }
        }}
      >
        <CardHeaderInfo
          title={state.info.title}
          statusMeta={groupMeta}
          sourceLabel={formatSource(state.info.source)}
          qualityLabel={QUALITY_LABELS[state.info.quality]}
          voice={state.info.meta?.voice}
        />

        <span className="dl-expand-hint" aria-hidden="true">
          {isExpanded ? "Нажмите, чтобы закрыть" : "Нажмите, чтобы открыть"}
        </span>

        <span className="dl-counter" title="Завершено / всего">
          {state.completed} / {totalCount}
        </span>

        <CardActions
          canPause={!isGroupCompleted && hasActive}
          canResume={!isGroupCompleted && hasPaused}
          canRetry={!isGroupCompleted && !hasPaused && hasFailed}
          canCancel
          cancelKey={state.id}
          confirmingCancel={!isGroupCompleted && confirmCancelKey === state.id}
          cancelLabel={isGroupCompleted ? "Убрать из списка" : "Отменить"}
          busy={stateBusy}
          onPause={handlePause}
          onResume={handleResume}
          onCancel={handleCancel}
        />
      </div>

      <div
        className={`dl-items-collapse ${
          isExpanded ? "dl-items-collapse--open" : ""
        }`}
      >
        <div className="dl-items-inner">
          <div className="dl-items-list">
            {items.map((file) => {
              const fileKey = `${state.id}:${file.id}`;
              return (
                <DownloadFileRow
                  key={file.id}
                  stateId={state.id}
                  file={file}
                  busy={stateBusy || Boolean(fileBusyKeys[fileKey])}
                  confirmingCancel={confirmCancelKey === fileKey}
                  onPause={onPause}
                  onResume={onResume}
                  onCancel={onCancel}
                />
              );
            })}
          </div>
        </div>
      </div>
    </article>
  );
});

export function DownloadsPage() {
  const {
    states,
    loading,
    error: loadError,
    stopDownload,
    resumeDownload,
    cancelDownload,
    dismissDownload,
  } = useDownloads();

  const [expandedIds, setExpandedIds] = useState<Record<string, boolean>>({});
  const [busyKeys, setBusyKeys] = useState<Record<string, boolean>>({});
  const [confirmCancelKey, setConfirmCancelKey] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const busyKeysRef = useRef(busyKeys);
  busyKeysRef.current = busyKeys;

  const confirmCancelKeyRef = useRef(confirmCancelKey);
  confirmCancelKeyRef.current = confirmCancelKey;

  useDismissable(
    Boolean(confirmCancelKey),
    () => setConfirmCancelKey(null),
    (target) => {
      const el = target instanceof HTMLElement ? target : target.parentElement;
      const btn = el?.closest<HTMLElement>("[data-cancel-key]");
      return (
        btn?.getAttribute("data-cancel-key") === confirmCancelKeyRef.current
      );
    }
  );

  const runAction = useCallback(
    async (key: string, fn: () => Promise<void>) => {
      if (busyKeysRef.current[key]) return;
      setBusyKeys((prev) => ({ ...prev, [key]: true }));
      setActionError(null);

      try {
        await fn();
      } catch (err) {
        setActionError(extractError(err, "Не удалось выполнить действие"));
      } finally {
        setBusyKeys((prev) => {
          if (!prev[key]) return prev;
          const next = { ...prev };
          delete next[key];
          return next;
        });
      }
    },
    []
  );

  const handlePause = useCallback(
    (stateId: string, fileId?: string) => {
      const key = fileId ? `${stateId}:${fileId}` : stateId;
      void runAction(key, () => stopDownload(stateId, fileId));
    },
    [runAction, stopDownload]
  );

  const handleResume = useCallback(
    (stateId: string, fileId?: string) => {
      const key = fileId ? `${stateId}:${fileId}` : stateId;
      void runAction(key, () => resumeDownload(stateId, fileId));
    },
    [runAction, resumeDownload]
  );

  const handleCancel = useCallback(
    (key: string, isCompleted: boolean, stateId: string, fileId?: string) => {
      if (isCompleted) {
        setConfirmCancelKey(null);
        dismissDownload(stateId);
        return;
      }

      if (confirmCancelKeyRef.current === key) {
        setConfirmCancelKey(null);
        void runAction(key, () => cancelDownload(stateId, fileId));
        return;
      }

      setConfirmCancelKey(key);
    },
    [cancelDownload, dismissDownload, runAction]
  );

  const handleToggleExpand = useCallback((stateId: string) => {
    setExpandedIds((prev) => ({ ...prev, [stateId]: !prev[stateId] }));
  }, []);

  const bannerError = actionError ?? loadError;

  return (
    <div className="page-layout downloads-page">
      <header className="page-topbar">
        <h1 className="page-title">Загрузки</h1>
      </header>

      {bannerError && (
        <div className="page-banners">
          <div className="banner banner--error" role="alert">
            {bannerError}
          </div>
        </div>
      )}

      <div className="page-scroll downloads-scroll">
        {loading ? (
          <div className="page-state">Загрузка очереди...</div>
        ) : states.length === 0 ? (
          <div className="downloads-empty">
            <DownloadArrowIcon
              className="downloads-empty-icon"
              size={34}
              strokeWidth={1.5}
            />
            <p className="downloads-empty-title">Сейчас ничего не скачивается</p>
          </div>
        ) : (
          <div className="downloads-list">
            {states.map((state) => {
              const items = state.items ?? [];
              const isSingle = state.total <= 1 && items.length <= 1;
              const stateBusy = Boolean(busyKeys[state.id]);

              if (isSingle) {
                return (
                  <DownloadSingleCard
                    key={state.id}
                    state={state}
                    busy={stateBusy}
                    confirmingCancel={confirmCancelKey === state.id}
                    onPause={handlePause}
                    onResume={handleResume}
                    onCancel={handleCancel}
                  />
                );
              }

              const prefix = `${state.id}:`;
              const cardConfirmKey =
                confirmCancelKey === state.id ||
                confirmCancelKey?.startsWith(prefix)
                  ? confirmCancelKey
                  : null;

              const hasFileBusy = Object.keys(busyKeys).some((k) =>
                k.startsWith(prefix)
              );

              return (
                <DownloadGroupCard
                  key={state.id}
                  state={state}
                  isExpanded={Boolean(expandedIds[state.id])}
                  stateBusy={stateBusy}
                  fileBusyKeys={hasFileBusy ? busyKeys : EMPTY_BUSY_MAP}
                  confirmCancelKey={cardConfirmKey}
                  onToggleExpand={handleToggleExpand}
                  onPause={handlePause}
                  onResume={handleResume}
                  onCancel={handleCancel}
                />
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}