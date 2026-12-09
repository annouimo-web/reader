export function resolvePath(fromFile: string, relative: string): string | undefined {
  if (/^(?:[\w+.-]+:|\/\/)/.test(relative)) return;
  const target = relative.split(/[?#]/, 1)[0];
  if (!target) return fromFile;
  const parts = target.startsWith('/') ? [] : fromFile.split('/').slice(0, -1);
  try {
    for (const segment of target.split('/')) {
      const part = decodeURIComponent(segment);
      if (/[\\/\x00-\x1f]/.test(part)) return;
      if (part === '..') {
        if (!parts.length) return;
        parts.pop();
      } else if (part && part !== '.') parts.push(part);
    }
  } catch { return; }
  return parts.join('/');
}

