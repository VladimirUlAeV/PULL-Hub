import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import type { Config } from "../../bindings/Hub/internal/entities";
import * as Setting from "../../bindings/Hub/internal/usecases/setting";
import { extractError } from "../utils/errors";

interface ConfigContextValue {
  config: Config | null;
  loading: boolean;
  error: string | null;
  updateConfig: (next: Config) => Promise<void>;
  resetConfig: () => Promise<Config>;
  refreshConfig: () => Promise<void>;
  selectSaveDir: () => Promise<string>;
}

const ConfigContext = createContext<ConfigContextValue | null>(null);

export function ConfigProvider({ children }: { children: ReactNode }) {
  const [config, setConfig] = useState<Config | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const refreshConfig = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const cfg = await Setting.Get();
      setConfig(cfg);
    } catch (err) {
      setError(`Не удалось загрузить настройки: ${extractError(err)}`);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refreshConfig();
  }, [refreshConfig]);

  const updateConfig = useCallback(async (next: Config) => {
    await Setting.Update(next);
    setConfig(next);
    setError(null);
  }, []);

  const resetConfig = useCallback(async () => {
    await Setting.Reset();
    const fresh = await Setting.Get();
    setConfig(fresh);
    setError(null);
    return fresh;
  }, []);

  const selectSaveDir = useCallback(async () => {
    return Setting.OpenExpWindow();
  }, []);

  const value = useMemo<ConfigContextValue>(
    () => ({
      config,
      loading,
      error,
      updateConfig,
      resetConfig,
      refreshConfig,
      selectSaveDir,
    }),
    [
      config,
      loading,
      error,
      updateConfig,
      resetConfig,
      refreshConfig,
      selectSaveDir,
    ]
  );

  return (
    <ConfigContext.Provider value={value}>{children}</ConfigContext.Provider>
  );
}

export function useConfig(): ConfigContextValue {
  const ctx = useContext(ConfigContext);
  if (!ctx) {
    throw new Error("useConfig должен вызываться внутри ConfigProvider");
  }
  return ctx;
}