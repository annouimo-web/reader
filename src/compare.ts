import type { Snapshot, TreeEntry, FileChange } from './types.js';

/** 搜索目录路径，不读取正文或建立全文索引。 */
export function searchPaths(snapshot: Snapshot, query: string): readonly TreeEntry[] {
  const needle = query.trim().toLowerCase();
  return needle ? snapshot.entries.filter(entry => entry.path.toLowerCase().includes(needle)) : [];
}

/** 比较任意两个同仓库快照的净变化。目录自身 SHA 变化不重复计入，
 * 文件对象、类型和 mode 任一不同即是修改；不推断重命名。 */
export function compare(baseline: Snapshot, current: Snapshot): FileChange[] {
  if (baseline.repository !== current.repository) throw new Error('Comparison requires the same repository');
  const before = new Map(baseline.entries.map(entry => [entry.path, entry]));
  const after = new Map(current.entries.map(entry => [entry.path, entry]));
  const changes: FileChange[] = [];
  for (const path of [...new Set([...before.keys(), ...after.keys()])].sort()) {
    const old = before.get(path);
    const next = after.get(path);
    if (old?.type === 'tree' && next?.type === 'tree') continue;
    if (old?.sha === next?.sha && old?.type === next?.type && old?.mode === next?.mode) continue;
    changes.push({ path, type: !old ? 'added' : !next ? 'deleted' : 'modified', before: old, after: next });
  }
  return changes;
}
