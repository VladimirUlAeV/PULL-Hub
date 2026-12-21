import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import "./HomePage.css";
import { SourcesDropdown } from "../components/SourcesDropdown";
import { CustomSelect } from "../components/CustomSelect";
import {
  ChevronDownIcon,
  ChevronRightIcon,
  DownloadArrowIcon,
  FolderIcon,
} from "../components/Icons";
import { useConfig } from "../context/ConfigContext";
import { useDownloadActions } from "../context/DownloadsContext";
import { QUALITY_LABELS, QUALITY_ORDER } from "../constants/media";
import { extractError } from "../utils/errors";
import {
  getBestScoredPlayer,
  getSortedEpisodes,
  getVoicePlayers,
  parseEpisodeSelection,
  pickBestVoice,
  pickQualityForPlayer,
} from "../utils/mediaSelection";
import { useDismissable } from "../hooks/useDismissable";
import { Search } from "../../bindings/Hub/internal/usecases/searchuscas";
import {
  MediaType,
  Quality,
  type DownloadFileInfo,
  type DownloadRequest,
  type SearchResult,
  type Season,
  type VoiceStudio,
} from "../../bindings/Hub/internal/entities/models";

type EpisodeMode = "all" | "custom";

export function HomePage() {
  const { config, updateConfig, selectSaveDir } = useConfig();
  const isNewTheme = config?.theme === 1;
  const defaultQuality = config?.defaultQuality ?? Quality.Q1080p;
  const saveDir = config?.saveDefault?.trim() ?? "";

  const { startDownload } = useDownloadActions();
  const [startingDownload, setStartingDownload] = useState(false);
  const [downloadAdded, setDownloadAdded] = useState(false);
  const addedTimerRef = useRef<number | null>(null);

  const [link, setLink] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<SearchResult | null>(null);
  const [isResultOpen, setIsResultOpen] = useState(false);

  const [advancedMode, setAdvancedMode] = useState(false);
  const [selectedSeasonNum, setSelectedSeasonNum] = useState<number | null>(
    null
  );
  const [selectedVoice, setSelectedVoice] = useState("");
  const [selectedPlayerName, setSelectedPlayerName] = useState("");
  const [manualQuality, setManualQuality] = useState<Quality | null>(null);

  const [episodeMode, setEpisodeMode] = useState<EpisodeMode>("all");
  const [customEpisodesInput, setCustomEpisodesInput] = useState("");
  const [episodeMenuOpen, setEpisodeMenuOpen] = useState(false);

  const [pickingDir, setPickingDir] = useState(false);
  const [isPathOpen, setIsPathOpen] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);

  const searchInputRef = useRef<HTMLInputElement>(null);
  const episodeComboRef = useRef<HTMLDivElement>(null);
  const episodeInputRef = useRef<HTMLInputElement>(null);
  const closeTimerRef = useRef<number | null>(null);
  const openRafRef = useRef<number | null>(null);

  // При смене приоритета качества в настройках пересчитываем автовыбор
  useEffect(() => {
    setSelectedVoice("");
    setSelectedPlayerName("");
    setManualQuality(null);
  }, [defaultQuality]);

  const series =
    result?.type === MediaType.MediaTypeSeries ? result.series ?? null : null;

  const seasons = useMemo<Season[]>(() => {
    if (!series?.seasons) return [];
    return series.seasons
      .filter((s): s is Season => s !== null)
      .sort((a, b) => a.number - b.number);
  }, [series]);

  const currentSeason = useMemo(
    () =>
      seasons.find((s) => s.number === selectedSeasonNum) ?? seasons[0] ?? null,
    [seasons, selectedSeasonNum]
  );

  const voices = useMemo(() => {
    const map = currentSeason?.voicetypes;
    if (!map) return [];
    return Object.entries(map).filter(
      (entry): entry is [string, VoiceStudio] => entry[1] !== null
    );
  }, [currentSeason]);

  const bestVoiceEntry = useMemo(
    () => pickBestVoice(voices, defaultQuality),
    [voices, defaultQuality]
  );

  const currentVoiceEntry = useMemo(
    () =>
      voices.find(([name]) => name === selectedVoice) ?? bestVoiceEntry ?? null,
    [voices, selectedVoice, bestVoiceEntry]
  );

  const players = useMemo(() => {
    if (!currentVoiceEntry) return [];
    return getVoicePlayers(currentVoiceEntry[1]);
  }, [currentVoiceEntry]);

  const bestPlayerEntry = useMemo(
    () => getBestScoredPlayer(players, defaultQuality)?.entry ?? null,
    [players, defaultQuality]
  );

  const activePlayerEntry = useMemo(() => {
    if (!advancedMode) return bestPlayerEntry;
    return (
      players.find(([name]) => name === selectedPlayerName) ??
      bestPlayerEntry ??
      null
    );
  }, [advancedMode, bestPlayerEntry, players, selectedPlayerName]);

  const activePlayer = activePlayerEntry?.[1] ?? null;
  const episodes = useMemo(() => getSortedEpisodes(activePlayer), [activePlayer]);

  const parsedCustomEpisodes = useMemo(() => {
    if (episodeMode !== "custom") {
      return { items: episodes, error: null };
    }
    return parseEpisodeSelection(customEpisodesInput, episodes);
  }, [episodeMode, customEpisodesInput, episodes]);

  const availableQualities = useMemo(() => {
    if (!activePlayer) return [];
    return QUALITY_ORDER.filter((q) => q <= activePlayer.quality);
  }, [activePlayer]);

  const activeQuality = useMemo(() => {
    if (!activePlayer) return defaultQuality;
    if (manualQuality !== null && availableQualities.includes(manualQuality)) {
      return manualQuality;
    }
    return pickQualityForPlayer(activePlayer, defaultQuality);
  }, [activePlayer, availableQualities, defaultQuality, manualQuality]);

  // Сбрасываем ручное качество и выбор серий при смене активного плеера
  useEffect(() => {
    setManualQuality(null);
    setEpisodeMode("all");
    setCustomEpisodesInput("");
    setEpisodeMenuOpen(false);
  }, [activePlayer]);

  const clearAnimationTimers = () => {
    if (closeTimerRef.current !== null) {
      window.clearTimeout(closeTimerRef.current);
      closeTimerRef.current = null;
    }
    if (openRafRef.current !== null) {
      window.cancelAnimationFrame(openRafRef.current);
      openRafRef.current = null;
    }
  };

  useEffect(() => {
    return () => {
      clearAnimationTimers();
      if (addedTimerRef.current !== null) {
        window.clearTimeout(addedTimerRef.current);
      }
    };
  }, []);

  const closeResult = (keepError = false) => {
    clearAnimationTimers();
    if (!keepError) setError(null);
    setSaveError(null);
    setEpisodeMenuOpen(false);

    if (!result) {
      setIsResultOpen(false);
      return;
    }

    setIsResultOpen(false);
    closeTimerRef.current = window.setTimeout(() => {
      setResult(null);
      setSelectedSeasonNum(null);
      setSelectedVoice("");
      setSelectedPlayerName("");
      setManualQuality(null);
      setEpisodeMode("all");
      setCustomEpisodesInput("");
      closeTimerRef.current = null;
    }, 320);
  };

  const handleLinkChange = (value: string) => {
    setLink(value);
    if (value.trim() === "") {
      closeResult();
    }
  };

  const handleClear = () => {
    setLink("");
    closeResult();
    searchInputRef.current?.focus();
  };

  useDismissable(
    episodeMenuOpen,
    () => setEpisodeMenuOpen(false),
    (target) => Boolean(episodeComboRef.current?.contains(target))
  );

  useEffect(() => {
    if (episodeMode === "custom") {
      episodeInputRef.current?.focus();
    }
  }, [episodeMode]);

  const handlePickSaveDir = async () => {
    if (!config || pickingDir) return;

    setPickingDir(true);
    setSaveError(null);

    try {
      const selectedPath = await selectSaveDir();
      if (selectedPath && selectedPath.trim() !== "") {
        await updateConfig({
          ...config,
          saveDefault: selectedPath.trim(),
        });
      }
    } catch (err) {
      setSaveError(extractError(err, "Не удалось изменить папку сохранения"));
    } finally {
      setPickingDir(false);
    }
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    const trimmed = link.trim();
    if (!trimmed || loading) return;

    if (closeTimerRef.current !== null) {
      window.clearTimeout(closeTimerRef.current);
      closeTimerRef.current = null;
      setResult(null);
    }

    setLoading(true);
    setError(null);
    setSaveError(null);

    try {
      const data = await Search(trimmed);
      clearAnimationTimers();

      if (!data) {
        setError("Парсер вернул пустой ответ");
        closeResult(true);
        return;
      }

      if (data.type !== MediaType.MediaTypeSeries || !data.series) {
        setError("Этот тип медиа пока не поддерживается");
        closeResult(true);
        return;
      }

      const alreadyOpen =
        isResultOpen &&
        result?.type === MediaType.MediaTypeSeries &&
        Boolean(result.series);

      setSelectedSeasonNum(null);
      setSelectedVoice("");
      setSelectedPlayerName("");
      setManualQuality(null);
      setResult(data);

      if (alreadyOpen) {
        setIsResultOpen(true);
      } else {
        openRafRef.current = window.requestAnimationFrame(() => {
          setIsResultOpen(true);
          openRafRef.current = null;
        });
      }
    } catch (err) {
      setError(extractError(err, "Не удалось выполнить поиск"));
    } finally {
      setLoading(false);
    }
  };

  const firstEp = episodes[0]?.[0];
  const lastEp = episodes[episodes.length - 1]?.[0];
  const customPlaceholder =
    firstEp && lastEp && firstEp !== lastEp ? `${firstEp}-${lastEp}` : "1-5";

  const hasCustomError =
    episodeMode === "custom" && Boolean(parsedCustomEpisodes.error);

  const selectedEpisodes = parsedCustomEpisodes.items;
  const canDownload =
    !pickingDir &&
    !startingDownload &&
    Boolean(saveDir) &&
    !hasCustomError &&
    selectedEpisodes.length > 0;

  const downloadTooltip = !saveDir
    ? "Выберите папку сохранения"
    : hasCustomError || selectedEpisodes.length === 0
      ? "Укажите серии для скачивания"
      : undefined;

  const handleDownload = async () => {
    if (!canDownload || !series || !activePlayerEntry) return;

    setStartingDownload(true);
    setSaveError(null);

    try {
      const titleDir =
        seasons.length > 1 && currentSeason
          ? `${series.name} — Сезон ${currentSeason.number}`
          : series.name;

      const files: DownloadFileInfo[] = selectedEpisodes.map(
        ([epNum, epUrl]) => ({
          filename:
            selectedEpisodes.length === 1 && episodes.length === 1
              ? series.name
              : `Серия ${epNum}`,
          url: epUrl,
        })
      );

      const meta: Record<string, string> = {
        mediatype: MediaType.MediaTypeSeries,
      };
      if (currentVoiceEntry?.[0]) {
        meta.voice = currentVoiceEntry[0];
      }

      const req: DownloadRequest = {
        info: {
          title: titleDir,
          source: series.source,
          player: activePlayerEntry[0],
          quality: activeQuality,
          titledir: titleDir,
          meta,
        },
        files,
      };

      await startDownload(req);

      setDownloadAdded(true);
      if (addedTimerRef.current !== null) {
        window.clearTimeout(addedTimerRef.current);
      }
      addedTimerRef.current = window.setTimeout(() => {
        setDownloadAdded(false);
        addedTimerRef.current = null;
      }, 1600);
    } catch (err) {
      setSaveError(extractError(err, "Не удалось запустить загрузку"));
    } finally {
      setStartingDownload(false);
    }
  };

  const hasOpenResult = Boolean(series) && isResultOpen;
  const showClearButton =
    !loading && (link.length > 0 || isResultOpen || error !== null);

  return (
    <section
      className={`home-page ${hasOpenResult ? "home-page--has-result" : ""}`}
    >
      <SourcesDropdown />

      <div className="home-spacer home-spacer--top" aria-hidden="true" />

      <div className="search-stage">
        <form className="search-bar" onSubmit={handleSubmit}>
          <input
            ref={searchInputRef}
            type="text"
            className="search-input"
            placeholder="Введите ссылку на источник..."
            value={link}
            onChange={(e) => handleLinkChange(e.target.value)}
            disabled={loading}
            spellCheck={false}
          />

          <button
            type="button"
            className={`search-clear ${
              showClearButton ? "search-clear--visible" : ""
            }`}
            onClick={handleClear}
            aria-label="Очистить поиск"
            title="Очистить"
            tabIndex={showClearButton ? 0 : -1}
            aria-hidden={!showClearButton}
          >
            <svg width="14" height="14" viewBox="0 0 14 14" fill="none">
              <path
                d="M3.5 3.5L10.5 10.5M10.5 3.5L3.5 10.5"
                stroke="currentColor"
                strokeWidth="1.6"
                strokeLinecap="round"
              />
            </svg>
          </button>

          <span className="search-divider" aria-hidden="true" />

          <button
            type="submit"
            className="search-submit"
            aria-label="Найти"
            disabled={loading}
          >
            {loading ? (
              <span className="search-spinner" aria-hidden="true" />
            ) : (
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none">
                <circle
                  cx="11"
                  cy="11"
                  r="6.5"
                  stroke="currentColor"
                  strokeWidth="1.7"
                />
                <path
                  d="M16 16L20.2 20.2"
                  stroke="currentColor"
                  strokeWidth="1.7"
                  strokeLinecap="round"
                />
              </svg>
            )}
          </button>
        </form>

        {error && <p className="search-error">{error}</p>}
      </div>

      <div
        className={`result-collapse ${
          hasOpenResult ? "result-collapse--open" : ""
        }`}
      >
        <div className="result-collapse-inner">
          {series && (
            <div className="result-stage">
              <div
                className={`result-layout ${
                  isNewTheme ? "result-layout--style2" : ""
                }`}
              >
                <div className="result-settings">
                  <div className="result-header">
                    <h2 className="result-heading">Предпросмотр</h2>

                    <label className="advanced-toggle">
                      <span>Расширенные настройки</span>
                      <input
                        type="checkbox"
                        checked={advancedMode}
                        onChange={(e) => setAdvancedMode(e.target.checked)}
                      />
                      <span className="toggle-track" aria-hidden="true" />
                    </label>
                  </div>

                  <p className="source-hint">
                    Если отсутствует нужная серия или озвучка, то попробуйте
                    снизить приоритет качества в настройках.
                  </p>

                  <div className="settings-group settings-group--source">
                    <span className="settings-group-label">Источник</span>
                    <div className="settings-controls">
                      <div className="control-field">
                        <span>Сезон</span>
                        <CustomSelect
                          value={
                            currentSeason ? String(currentSeason.number) : ""
                          }
                          options={seasons.map((s) => ({
                            value: String(s.number),
                            label: `Сезон ${s.number}`,
                          }))}
                          onChange={(val) => setSelectedSeasonNum(Number(val))}
                          disabled={seasons.length === 0}
                        />
                      </div>

                      <div className="control-field">
                        <span>Озвучка</span>
                        <CustomSelect
                          value={currentVoiceEntry?.[0] ?? ""}
                          options={voices.map(([name]) => ({
                            value: name,
                            label: name,
                          }))}
                          onChange={(val) => {
                            setSelectedVoice(val);
                            setSelectedPlayerName("");
                          }}
                          disabled={voices.length === 0}
                        />
                      </div>

                      <div className="control-field">
                        <div className="control-label-row">
                          <span>
                            Серии
                            {episodeMode === "custom" &&
                              !parsedCustomEpisodes.error &&
                              parsedCustomEpisodes.items.length > 0 &&
                              ` (${parsedCustomEpisodes.items.length})`}
                          </span>

                          <div className="help-wrap">
                            <span
                              className="help-badge"
                              aria-label="Формат ввода серий"
                            >
                              ?
                            </span>
                            <div className="help-tooltip" role="tooltip">
                              Укажите диапазон или номера через запятую.
                              <br />
                              Например: <b>1-5</b> или <b>1, 3, 5-8</b>
                            </div>
                          </div>
                        </div>

                        <div
                          ref={episodeComboRef}
                          className={`episode-combo ${
                            hasCustomError ? "episode-combo--error" : ""
                          } ${
                            episodes.length === 0
                              ? "episode-combo--disabled"
                              : ""
                          }`}
                        >
                          {episodeMode === "all" ? (
                            <button
                              type="button"
                              className="episode-combo-display"
                              disabled={episodes.length === 0}
                              onClick={() => setEpisodeMenuOpen((open) => !open)}
                            >
                              Все ({episodes.length})
                            </button>
                          ) : (
                            <input
                              ref={episodeInputRef}
                              type="text"
                              className="episode-combo-input"
                              placeholder={customPlaceholder}
                              value={customEpisodesInput}
                              disabled={episodes.length === 0}
                              onChange={(e) =>
                                setCustomEpisodesInput(e.target.value)
                              }
                              spellCheck={false}
                            />
                          )}

                          <button
                            type="button"
                            className={`episode-combo-arrow ${
                              episodeMenuOpen ? "is-open" : ""
                            }`}
                            aria-label="Выбрать режим серий"
                            disabled={episodes.length === 0}
                            onClick={() => setEpisodeMenuOpen((open) => !open)}
                          >
                            <ChevronDownIcon size={12} strokeWidth={1.6} />
                          </button>

                          {episodeMenuOpen && (
                            <div className="episode-combo-menu">
                              <button
                                type="button"
                                className={`episode-combo-option ${
                                  episodeMode === "all" ? "is-active" : ""
                                }`}
                                onClick={() => {
                                  setEpisodeMode("all");
                                  setEpisodeMenuOpen(false);
                                }}
                              >
                                Все ({episodes.length})
                              </button>
                              <button
                                type="button"
                                className={`episode-combo-option ${
                                  episodeMode === "custom" ? "is-active" : ""
                                }`}
                                onClick={() => {
                                  setEpisodeMode("custom");
                                  setEpisodeMenuOpen(false);
                                }}
                              >
                                Пользовательский
                              </button>
                            </div>
                          )}
                        </div>
                      </div>

                      <div className="control-field">
                        <span>Качество</span>
                        <CustomSelect
                          value={String(activeQuality)}
                          options={availableQualities.map((q) => ({
                            value: String(q),
                            label: QUALITY_LABELS[q] ?? `${q}`,
                          }))}
                          onChange={(val) =>
                            setManualQuality(Number(val) as Quality)
                          }
                          disabled={availableQualities.length === 0}
                        />
                      </div>
                    </div>

                    {hasCustomError && (
                      <p className="control-error">
                        {parsedCustomEpisodes.error}
                      </p>
                    )}
                  </div>

                  <div
                    className={`settings-group settings-group--player ${
                      advancedMode ? "settings-group--visible" : ""
                    }`}
                    aria-hidden={!advancedMode}
                  >
                    <div className="settings-controls">
                      <div className="control-field">
                        <span>Плеер</span>
                        <CustomSelect
                          value={activePlayerEntry?.[0] ?? ""}
                          options={players.map(([name]) => ({
                            value: name,
                            label: name,
                          }))}
                          onChange={setSelectedPlayerName}
                          disabled={!advancedMode || players.length === 0}
                        />
                      </div>
                    </div>
                  </div>

                  <div className="settings-group settings-group--save">
                    <span className="settings-group-label">Сохранение</span>
                    <div className="settings-controls settings-controls--save">
                      <button
                        type="button"
                        className="download-btn"
                        onClick={handleDownload}
                        disabled={!canDownload}
                        title={downloadTooltip}
                      >
                        <DownloadArrowIcon size={15} strokeWidth={2} />
                        <span>
                          {startingDownload
                            ? "Запуск..."
                            : downloadAdded
                              ? "Добавлено"
                              : "Скачать"}
                        </span>
                      </button>

                      <div className="save-path-pill">
                        <button
                          type="button"
                          className="save-path-folder-btn"
                          onClick={handlePickSaveDir}
                          disabled={pickingDir || !config}
                          aria-label="Выбрать папку сохранения"
                          title={
                            saveDir
                              ? `Изменить папку (${saveDir})`
                              : "Выбрать папку сохранения"
                          }
                        >
                          <FolderIcon size={17} strokeWidth={1.6} />
                        </button>

                        <span className="save-path-divider" aria-hidden="true" />

                        <div
                          className={`save-path-drawer ${
                            isPathOpen ? "save-path-drawer--open" : ""
                          }`}
                        >
                          <div className="save-path-drawer-inner">
                            <span
                              className={`save-path-text ${
                                !saveDir ? "save-path-text--empty" : ""
                              }`}
                              title={saveDir || "Папка не выбрана"}
                            >
                              {saveDir || "Папка не выбрана"}
                            </span>
                          </div>
                        </div>

                        <button
                          type="button"
                          className={`save-path-toggle ${
                            isPathOpen ? "is-open" : ""
                          }`}
                          onClick={() => setIsPathOpen((prev) => !prev)}
                          aria-expanded={isPathOpen}
                          aria-label={
                            isPathOpen
                              ? "Скрыть путь сохранения"
                              : "Показать путь сохранения"
                          }
                          title={isPathOpen ? "Скрыть путь" : "Показать путь"}
                        >
                          <ChevronRightIcon size={12} strokeWidth={1.6} />
                        </button>
                      </div>
                    </div>

                    {saveError && <p className="control-error">{saveError}</p>}
                  </div>
                </div>

                <aside className="result-preview">
                  <div className="preview-poster">
                    {series.picture ? (
                      <img src={series.picture} alt={series.name} />
                    ) : (
                      <div className="preview-placeholder">Нет обложки</div>
                    )}
                  </div>
                  <h3 className="preview-title">{series.name}</h3>
                </aside>
              </div>
            </div>
          )}
        </div>
      </div>

      <div className="home-spacer home-spacer--bottom" aria-hidden="true" />
    </section>
  );
}