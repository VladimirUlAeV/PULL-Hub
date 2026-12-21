import { Quality } from "../../bindings/Hub/internal/entities";
import type { SelectOption } from "../components/CustomSelect";

export const THEME_OPTIONS: SelectOption[] = [
  { value: "0", label: "По умолчанию" },
  { value: "1", label: "Новый стиль" },
];

export const QUALITY_ORDER: Quality[] = [
  Quality.Q720p,
  Quality.Q1080p,
  Quality.Q1440p,
  Quality.Q2160p,
];

export const QUALITY_LABELS: Record<number, string> = {
  [Quality.Q720p]: "720p",
  [Quality.Q1080p]: "1080p",
  [Quality.Q1440p]: "1440p",
  [Quality.Q2160p]: "2160p (4K)",
};

export const QUALITY_OPTIONS: SelectOption[] = QUALITY_ORDER.map((q) => ({
  value: String(q),
  label: QUALITY_LABELS[q] ?? String(q),
}));

export const DOWNLOAD_MODE_OPTIONS: SelectOption[] = [
  { value: "0", label: "Мультипоточное (в 3 потока)" },
  { value: "1", label: "Последовательно" },
];

export const AUTO_RESUME_OPTIONS: SelectOption[] = [
  { value: "0", label: "Ставить на паузу" },
  { value: "1", label: "Продолжать сразу" },
];