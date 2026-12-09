import type { Snapshot, TreeEntry } from './types.js';
import { RepositoryStore } from './agents/store.js';

// 不允许读取超过此硬上限的 Git blob；界面可以进一步降低上限。
export const maximumBlobSize = 5 * 1024 * 1024;

/** 快照只持有一个提交的完整目录。正文读取必须使用目录中的 blob SHA，
 * 不能重新解析分支。公开性被撤销后，即使原快照仍存在，也不得继续读。 */
export function createSnapshot(store: RepositoryStore, repository: string, commit: string,
  entries: readonly TreeEntry[], epoch: number | undefined): Snapshot {
  store.checkEpoch(repository, epoch);
  const index = new Map(entries.map(entry => [entry.path, entry]));
  return {
    repository, commit, entries,
    async readFile(path, maxBytes = maximumBlobSize) {
      store.checkEpoch(repository, epoch);
      const entry = index.get(path);
      if (entry?.type !== 'blob') throw new Error('Path is not a file');
      if (entry.size === undefined || entry.size > Math.min(maximumBlobSize, maxBytes)) {
        throw new Error('File exceeds the reading limit');
      }
      return store.readBlob(repository, entry.sha);
    },
  };
}
