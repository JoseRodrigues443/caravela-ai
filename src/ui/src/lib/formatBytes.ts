/** Human-readable byte size (base 1024). */
export function formatBytes(n: number, fractionDigits = 1): string {
  if (n === 0 || !Number.isFinite(n)) return '0 B';
  const abs = Math.abs(n);
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let i = 0;
  let v = abs;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  const sign = n < 0 ? '-' : '';
  return `${sign}${v.toFixed(i === 0 ? 0 : fractionDigits)} ${units[i]}`;
}
