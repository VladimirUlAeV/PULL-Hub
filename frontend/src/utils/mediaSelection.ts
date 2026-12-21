import { QUALITY_ORDER } from "../constants/media";
import {
  Quality,
  type Player,
  type VoiceStudio,
} from "../../bindings/Hub/internal/entities/models";

export interface ParsedEpisodes {
  items: [string, string][];
  error: string | null;
}

export interface ScoredPlayer {
  entry: [string, Player];
  effectiveQuality: Quality;
  episodeCount: number;
}

export function countEpisodes(player: Player | null): number {
  const raw = player?.episodes;
  if (!raw) return 0;

  let count = 0;
  for (const value of Object.values(raw)) {
    if (typeof value === "string") count++;
  }
  return count;
}

export function getSortedEpisodes(player: Player | null): [string, string][] {
  const raw = player?.episodes;
  if (!raw) return [];

  return Object.entries(raw)
    .filter((entry): entry is [string, string] => typeof entry[1] === "string")
    .sort(([a], [b]) => Number(a) - Number(b));
}

export function getEffectiveQuality(
  playerQuality: Quality,
  target: Quality
): Quality {
  return Math.min(playerQuality, target) as Quality;
}

export function pickQualityForPlayer(player: Player, target: Quality): Quality {
  const available = QUALITY_ORDER.filter((q) => q <= player.quality);
  if (available.length === 0) return player.quality;

  const notAbove = available.filter((q) => q <= target);
  return notAbove.length > 0 ? notAbove[notAbove.length - 1] : available[0];
}

function compareScoredPlayers(a: ScoredPlayer, b: ScoredPlayer): number {
  if (b.effectiveQuality !== a.effectiveQuality) {
    return b.effectiveQuality - a.effectiveQuality;
  }
  if (b.episodeCount !== a.episodeCount) {
    return b.episodeCount - a.episodeCount;
  }
  if (b.entry[1].quality !== a.entry[1].quality) {
    return b.entry[1].quality - a.entry[1].quality;
  }
  return a.entry[0].localeCompare(b.entry[0]);
}

export function getVoicePlayers(voice: VoiceStudio): [string, Player][] {
  const map = voice.players;
  if (!map) return [];
  return Object.entries(map).filter(
    (entry): entry is [string, Player] => entry[1] !== null
  );
}

export function getBestScoredPlayer(
  players: [string, Player][],
  targetQuality: Quality
): ScoredPlayer | null {
  let best: ScoredPlayer | null = null;

  for (const entry of players) {
    const candidate: ScoredPlayer = {
      entry,
      effectiveQuality: getEffectiveQuality(entry[1].quality, targetQuality),
      episodeCount: countEpisodes(entry[1]),
    };

    if (!best || compareScoredPlayers(candidate, best) < 0) {
      best = candidate;
    }
  }

  return best;
}

export function pickBestVoice(
  voices: [string, VoiceStudio][],
  targetQuality: Quality
): [string, VoiceStudio] | null {
  let bestEntry: [string, VoiceStudio] | null = null;
  let bestPlayer: ScoredPlayer | null = null;

  for (const entry of voices) {
    const candidatePlayer = getBestScoredPlayer(
      getVoicePlayers(entry[1]),
      targetQuality
    );

    if (!bestEntry) {
      bestEntry = entry;
      bestPlayer = candidatePlayer;
      continue;
    }

    if (!bestPlayer && !candidatePlayer) {
      if (entry[0].localeCompare(bestEntry[0]) < 0) {
        bestEntry = entry;
      }
      continue;
    }
    if (!candidatePlayer) continue;
    if (!bestPlayer) {
      bestEntry = entry;
      bestPlayer = candidatePlayer;
      continue;
    }

    const cmp = compareScoredPlayers(candidatePlayer, bestPlayer);
    if (cmp < 0 || (cmp === 0 && entry[0].localeCompare(bestEntry[0]) < 0)) {
      bestEntry = entry;
      bestPlayer = candidatePlayer;
    }
  }

  return bestEntry;
}

export function parseEpisodeSelection(
  input: string,
  episodes: [string, string][]
): ParsedEpisodes {
  const trimmed = input.trim();
  if (!trimmed) {
    return { items: [], error: null };
  }

  const byNum = new Map<number, [string, string]>();
  for (const ep of episodes) {
    byNum.set(Number(ep[0]), ep);
  }

  const selectedNums = new Set<number>();
  const parts = trimmed.split(",");

  for (const rawPart of parts) {
    const part = rawPart.trim();
    if (!part) {
      return { items: [], error: "Лишняя запятая в списке серий" };
    }

    const rangeMatch = part.match(/^(\d+)\s*[-–—]\s*(\d+)$/);
    if (rangeMatch) {
      const start = Number(rangeMatch[1]);
      const end = Number(rangeMatch[2]);

      if (start > end) {
        return { items: [], error: `Неверный диапазон: ${start}-${end}` };
      }

      for (let n = start; n <= end; n++) {
        if (!byNum.has(n)) {
          return { items: [], error: `Серия ${n} не найдена` };
        }
        selectedNums.add(n);
      }
      continue;
    }

    if (/^\d+$/.test(part)) {
      const n = Number(part);
      if (!byNum.has(n)) {
        return { items: [], error: `Серия ${n} не найдена` };
      }
      selectedNums.add(n);
      continue;
    }

    return { items: [], error: `Неверный формат: «${part}»` };
  }

  const items = Array.from(selectedNums)
    .sort((a, b) => a - b)
    .map((n) => byNum.get(n)!);

  return { items, error: null };
}