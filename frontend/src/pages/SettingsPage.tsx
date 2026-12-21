import { useEffect, useMemo, useState, type ReactNode } from "react";
import "./SettingsPage.css";
import { CustomSelect } from "../components/CustomSelect";
import { PathPicker } from "../components/PathPicker";
import { useConfig } from "../context/ConfigContext";
import {
  AUTO_RESUME_OPTIONS,
  DOWNLOAD_MODE_OPTIONS,
  QUALITY_OPTIONS,
  THEME_OPTIONS,
} from "../constants/media";
import { extractError } from "../utils/errors";
import type {
  ARDM,
  Config,
  DMode,
  Quality,
  Theme,
} from "../../bindings/Hub/internal/entities";

interface SettingRowProps {
  label: string;
  description: string;
  children: ReactNode;
}

function SettingRow({ label, description, children }: SettingRowProps) {
  return (
    <div className="settings-row">
      <div className="settings-row-info">
        <span className="settings-row-label">{label}</span>
        <span className="settings-row-desc">{description}</span>
      </div>
      {children}
    </div>
  );
}

export function SettingsPage() {
  const {
    config: saved,
    loading,
    error: loadError,
    updateConfig,
    resetConfig,
    selectSaveDir,
  } = useConfig();

  const [draft, setDraft] = useState<Config | null>(saved);
  const [pickingDir, setPickingDir] = useState(false);
  const [saving, setSaving] = useState(false);
  const [resetting, setResetting] = useState(false);
  const [confirmReset, setConfirmReset] = useState(false);

  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  useEffect(() => {
    if (saved) {
      setDraft(saved);
    }
  }, [saved]);

  useEffect(() => {
    if (!notice) return;
    const timer = window.setTimeout(() => setNotice(null), 2600);
    return () => window.clearTimeout(timer);
  }, [notice]);

  useEffect(() => {
    if (!confirmReset) return;
    const timer = window.setTimeout(() => setConfirmReset(false), 3500);
    return () => window.clearTimeout(timer);
  }, [confirmReset]);

  const isDirty = useMemo(() => {
    if (!saved || !draft) return false;
    return (
      draft.theme !== saved.theme ||
      draft.downloadmode !== saved.downloadmode ||
      draft.autoResumeDownloadMode !== saved.autoResumeDownloadMode ||
      draft.saveDefault !== saved.saveDefault ||
      draft.defaultQuality !== saved.defaultQuality ||
      draft.log !== saved.log
    );
  }, [saved, draft]);

  const isBusy = pickingDir || saving || resetting;

  const handlePickSaveDir = async () => {
    if (!draft || isBusy) return;

    setPickingDir(true);
    setError(null);

    try {
      const selectedPath = await selectSaveDir();
      if (selectedPath && selectedPath.trim() !== "") {
        setDraft({ ...draft, saveDefault: selectedPath });
      }
    } catch (err) {
      setError(extractError(err));
    } finally {
      setPickingDir(false);
    }
  };

  const handleSave = async () => {
    if (!draft || saving) return;

    const nextConfig: Config = {
      ...draft,
      saveDefault: draft.saveDefault.trim(),
    };

    setSaving(true);
    setError(null);
    setNotice(null);

    try {
      await updateConfig(nextConfig);
      setNotice("Настройки сохранены");
    } catch (err) {
      setError(extractError(err));
    } finally {
      setSaving(false);
    }
  };

  const handleReset = async () => {
    if (resetting) return;

    if (!confirmReset) {
      setConfirmReset(true);
      return;
    }

    setConfirmReset(false);
    setResetting(true);
    setError(null);
    setNotice(null);

    try {
      await resetConfig();
      setNotice("Настройки сброшены по умолчанию");
    } catch (err) {
      setError(extractError(err));
    } finally {
      setResetting(false);
    }
  };

  const handleDiscard = () => {
    if (!saved) return;
    setDraft(saved);
    setError(null);
  };

  if (loading) {
    return (
      <div className="page-layout settings-page">
        <div className="page-topbar">
          <h1 className="page-title">Настройки</h1>
        </div>
        <div className="page-scroll">
          <div className="page-state">Загрузка настроек...</div>
        </div>
      </div>
    );
  }

  if (!draft) {
    return (
      <div className="page-layout settings-page">
        <div className="page-topbar">
          <h1 className="page-title">Настройки</h1>
        </div>
        <div className="page-scroll">
          <div className="banner banner--error">
            {loadError ?? "Настройки недоступны"}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="page-layout settings-page">
      <header className="page-topbar">
        <h1 className="page-title">Настройки</h1>

        <div className="page-actions">
          <button
            type="button"
            className="btn btn--primary"
            onClick={handleSave}
            disabled={!isDirty || isBusy}
          >
            {saving ? "Сохранение..." : "Сохранить"}
          </button>

          <button
            type="button"
            className={`btn ${confirmReset ? "btn--danger" : "btn--secondary"}`}
            onClick={handleReset}
            disabled={isBusy}
          >
            {resetting
              ? "Сброс..."
              : confirmReset
                ? "Подтвердить сброс?"
                : "Сбросить"}
          </button>

          {isDirty && (
            <button
              type="button"
              className="btn btn--ghost"
              onClick={handleDiscard}
              disabled={isBusy}
            >
              Отменить
            </button>
          )}
        </div>
      </header>

      {(error || notice) && (
        <div className="page-banners">
          {error && (
            <div className="banner banner--error" role="alert">
              {error}
            </div>
          )}
          {notice && (
            <div className="banner banner--ok" role="status">
              {notice}
            </div>
          )}
        </div>
      )}

      <div className="page-scroll">
        <div className="settings-content">
          <section className="settings-group">
            <h2 className="settings-group-title">Приложения</h2>

            <SettingRow
              label="Тема"
              description="Оформление результатов на главной странице"
            >
              <CustomSelect
                value={String(draft.theme)}
                options={THEME_OPTIONS}
                onChange={(val) =>
                  setDraft({ ...draft, theme: Number(val) as Theme })
                }
              />
            </SettingRow>

            <SettingRow
              label="Папка сохранения по умолчанию"
              description="Путь для сохранения скачанных файлов"
            >
              <PathPicker
                value={draft.saveDefault}
                onClick={handlePickSaveDir}
                disabled={isBusy}
                placeholder="Выберите папку для сохранения"
              />
            </SettingRow>

            <SettingRow
              label="Режим скачивания"
              description="Загружать несколько файлов параллельно или строго по очереди"
            >
              <CustomSelect
                value={String(draft.downloadmode)}
                options={DOWNLOAD_MODE_OPTIONS}
                onChange={(val) =>
                  setDraft({ ...draft, downloadmode: Number(val) as DMode })
                }
              />
            </SettingRow>

            <SettingRow
              label="Незавершённые загрузки"
              description="Поведение активных загрузок после перезапуска программы"
            >
              <CustomSelect
                value={String(draft.autoResumeDownloadMode)}
                options={AUTO_RESUME_OPTIONS}
                onChange={(val) =>
                  setDraft({
                    ...draft,
                    autoResumeDownloadMode: Number(val) as ARDM,
                  })
                }
              />
            </SettingRow>

            <SettingRow
              label="Приоритет качества"
              description="Автоматически подбирается при поиске (если доступно)"
            >
              <CustomSelect
                value={String(draft.defaultQuality)}
                options={QUALITY_OPTIONS}
                onChange={(val) =>
                  setDraft({ ...draft, defaultQuality: Number(val) as Quality })
                }
              />
            </SettingRow>
          </section>

          <section className="settings-group">
            <h2 className="settings-group-title">Для разработчиков</h2>

            <SettingRow
              label="Запись логов"
              description="Сохранять технические события и ошибки работы программы в файл"
            >
              <button
                type="button"
                role="switch"
                aria-checked={draft.log}
                aria-label="Запись логов"
                className={`settings-switch ${draft.log ? "is-on" : ""}`}
                onClick={() => setDraft({ ...draft, log: !draft.log })}
              >
                <span className="settings-switch-thumb" />
              </button>
            </SettingRow>
          </section>
        </div>
      </div>
    </div>
  );
}