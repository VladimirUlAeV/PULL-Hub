export function extractError(
  err: unknown,
  fallback = "Не удалось выполнить операцию"
): string {
  if (err instanceof Error && err.message) return err.message;
  if (typeof err === "string" && err.trim()) return err;
  return fallback;
}