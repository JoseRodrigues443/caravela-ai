/** Same rules as backend: config name vs installed id (e.g. foo vs foo:latest). */
export function ollamaNameMatches(configured: string, installedId: string): boolean {
  const a = configured.trim().toLowerCase();
  const b = installedId.trim().toLowerCase();
  if (!a || !b) return false;
  if (a === b) return true;
  return b.startsWith(`${a}:`) || a.startsWith(`${b}:`);
}

export function rowIsInLoadedSet(installedId: string, loadedIds: string[]): boolean {
  return loadedIds.some((lid) => ollamaNameMatches(lid, installedId));
}

export function rowIsProtected(
  installedId: string,
  localModel: string,
  embeddingModel: string
): boolean {
  return ollamaNameMatches(localModel, installedId) || ollamaNameMatches(embeddingModel, installedId);
}
