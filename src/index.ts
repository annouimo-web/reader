// Reader 的公开 API。先理解固定快照与净变化，再按需进入实现。
export type { TreeEntry, Snapshot, Repository, Branch, Commit, FileChange } from './types.js';
export { Reader } from './reader.js';
export { searchPaths, compare } from './compare.js';
export { resolvePath } from './agents/path.js';
export type { RateLimit } from './agents/github.js';
export { GitHubError } from './agents/github.js';
