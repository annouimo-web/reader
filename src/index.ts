import { ReaderCache } from './cache.js';

export interface TreeEntry {
  path: string;
  type: 'tree' | 'blob' | 'commit';
  sha: string;
  mode: string;
  size?: number;
}

export interface Snapshot {
  readonly repository: string;
  readonly commit: string;
  readonly entries: readonly TreeEntry[];
  readFile(path: string, maxBytes?: number): Promise<Uint8Array>;
}

export type Repository = { fullName: string; defaultBranch: string; archived: boolean };
export type Branch = { name: string; commit: string };
export type Commit = { sha: string; message: string; parents: string[]; date?: string; author?: string };
export type FileChange = { path: string; type: 'added' | 'deleted' | 'modified'; before?: TreeEntry; after?: TreeEntry };

export class GitHubError extends Error {
  constructor(message: string, readonly status: number, readonly reset?: number) {
    super(message);
  }
}

const api = 'https://api.github.com';
const shaPattern = /^[0-9a-f]{40}$/i;
const ownerPattern = /^[\w-]+$/;
const maximumBlobSize = 5 * 1024 * 1024;
type GitRepository = { full_name: string; default_branch: string; archived: boolean; private: boolean; visibility: string };
type GitBranch = { name: string; commit: { sha: string } };
type GitCommit = { sha: string; parents: { sha: string }[]; commit: { message: string; tree: { sha: string }; committer?: { date?: string }; author?: { name?: string; date?: string } } };
type GitTree = { truncated: boolean; tree: TreeEntry[] };

export class Reader {
  readonly cache: ReaderCache;
  private readonly pending = new Map<string, Promise<unknown>>();
  private readonly revoked = new Map<string, number>();
  private readonly blocked = new Set<string>();

  constructor(private readonly fetcher: typeof fetch = globalThis.fetch.bind(globalThis), cacheBytes = 32 * 1024 * 1024) {
    this.cache = new ReaderCache(cacheBytes);
  }

  async listRepositories(owner: string, refresh = false): Promise<Repository[]> {
    if (!ownerPattern.test(owner)) throw new Error('Invalid GitHub owner');
    const key = 'owner:' + owner.toLowerCase();
    return this.load(key, async () => {
      const data = await this.pages<GitRepository>('/users/' + owner + '/repos');
      return data.filter(repo => !repo.private && repo.visibility === 'public').map(repo => ({
        fullName: repo.full_name.toLowerCase(), defaultBranch: repo.default_branch, archived: repo.archived,
      }));
    }, refresh);
  }

  async listBranches(repository: string, refresh = false): Promise<Branch[]> {
    const repo = this.normalize(repository);
    await this.publicRepository(repo, refresh);
    return this.load(this.key(repo, 'branches'), async () =>
      (await this.pages<GitBranch>('/repos/' + repo + '/branches'))
        .map(branch => ({ name: branch.name, commit: branch.commit.sha })), refresh, repo);
  }

  /** Refresh the tracked branch without changing any open snapshot. */
  async resolveBranch(repository: string, branch: string): Promise<string> {
    const repo = this.normalize(repository);
    await this.publicRepository(repo, true);
    const { data } = await this.get<GitBranch>('/repos/' + repo + '/branches/' + encodeURIComponent(branch));
    this.assertAccessible(repo);
    return data.commit.sha;
  }

  /** A snapshot is always opened by commit SHA. Its files are read by blob SHA. */
  async open(repository: string, commit: string): Promise<Snapshot> {
    const repo = this.normalize(repository);
    if (!shaPattern.test(commit)) throw new Error('A full commit SHA is required');
    await this.publicRepository(repo);
    const version = this.revoked.get(repo);
    const revision = await this.load(this.key(repo, 'commit:' + commit), async () =>
      (await this.get<GitCommit>('/repos/' + repo + '/commits/' + commit)).data, false, repo);
    const entries = await this.load(this.key(repo, 'tree:' + revision.commit.tree.sha),
      () => this.readTree(repo, revision.commit.tree.sha), false, repo);
    if (version !== this.revoked.get(repo)) throw new Error('Repository access changed');
    const index = new Map(entries.map(entry => [entry.path, entry]));
    return {
      repository: repo, commit: revision.sha, entries,
      readFile: async (path, maxBytes = maximumBlobSize) => {
        this.assertAccessible(repo);
        if (version !== this.revoked.get(repo)) throw new Error('Repository access changed');
        const entry = index.get(path);
        if (entry?.type !== 'blob') throw new Error('Path is not a file');
        if (entry.size === undefined || entry.size > Math.min(maximumBlobSize, maxBytes)) {
          throw new Error('File exceeds the reading limit');
        }
        const blob = await this.load(this.key(repo, 'blob:' + entry.sha), async () =>
          (await this.get<{ content: string; encoding: string }>('/repos/' + repo + '/git/blobs/' + entry.sha)).data, false, repo);
        if (blob.encoding !== 'base64') throw new Error('Unsupported blob encoding');
        return Uint8Array.from(atob(blob.content.replace(/\s/g, '')), c => c.charCodeAt(0));
      },
    };
  }

  async listCommits(repository: string, start: string, page = 1): Promise<{ commits: Commit[]; next?: number }> {
    const repo = this.normalize(repository);
    if (!shaPattern.test(start) || !Number.isSafeInteger(page) || page < 1) throw new Error('Invalid history cursor');
    await this.publicRepository(repo);
    return this.load(this.key(repo, 'history:v2:' + start + ':' + page), async () => {
      const { data, next } = await this.get<GitCommit[]>('/repos/' + repo + '/commits?sha=' + start + '&per_page=25&page=' + page);
      return { commits: data.map(item => {
        if (!Array.isArray(item.parents)) throw new Error('GitHub did not return commit parents');
        return { sha: item.sha, message: item.commit.message, parents: item.parents.map(parent => parent.sha),
          date: item.commit.committer?.date ?? item.commit.author?.date, author: item.commit.author?.name };
      }), next: next ? page + 1 : undefined };
    }, false, repo);
  }

  private normalize(repository: string): string {
    if (!/^[\w-]+\/[\w.-]+$/.test(repository) || /\/\.{1,2}$/.test(repository)) throw new Error('Invalid GitHub repository');
    return repository.toLowerCase();
  }

  private key(repo: string, item: string): string {
    return 'repo:' + repo + ':' + item;
  }

  isAccessible(repository: string): boolean {
    return !this.blocked.has(this.normalize(repository));
  }

  private assertAccessible(repo: string): void {
    if (this.blocked.has(repo)) throw new GitHubError('Repository is no longer publicly accessible', 404);
  }

  private async publicRepository(repo: string, refresh = false): Promise<void> {
    if (!refresh) this.assertAccessible(repo);
    await this.load(this.key(repo, 'public'), async () => {
      try {
        const { data } = await this.get<GitRepository>('/repos/' + repo);
        if (data.private || data.visibility !== 'public') throw new GitHubError('Repository is not public', 404);
        if (data.full_name.toLowerCase() !== repo) throw new GitHubError('Repository has moved', 404);
      } catch (error) {
        if (error instanceof GitHubError && [404, 410, 451].includes(error.status)) {
          this.blocked.add(repo);
          this.revoked.set(repo, (this.revoked.get(repo) ?? 0) + 1);
          await this.cache.clearRepository(repo);
        }
        throw error;
      }
      this.blocked.delete(repo);
      return true;
    }, refresh);
    this.assertAccessible(repo);
  }

  private async load<T>(key: string, fetch: () => Promise<T>, refresh = false, repo?: string): Promise<T> {
    const version = repo && this.revoked.get(repo);
    const check = () => {
      if (!repo) return;
      this.assertAccessible(repo);
      if (version !== this.revoked.get(repo)) throw new Error('Repository access changed');
    };
    check();
    if (!refresh) {
      const cached = await this.cache.get<T>(key).catch(() => undefined);
      check();
      if (cached !== undefined) return cached;
    }
    const inflight = this.pending.get(key) as Promise<T> | undefined;
    if (inflight) {
      const value = await inflight;
      check();
      return value;
    }
    const operation = (async () => {
      const value = await fetch();
      check();
      await this.cache.put(key, value).catch(() => {});
      check();
      return value;
    })();
    this.pending.set(key, operation);
    try { return await operation; }
    finally { this.pending.delete(key); }
  }

  private async get<T>(path: string): Promise<{ data: T; next: boolean }> {
    const response = await this.fetcher(api + path, {
      credentials: 'omit',
      headers: { Accept: 'application/vnd.github+json' },
      signal: AbortSignal.timeout(20_000),
    });
    if (!response.ok) {
      const limited = response.status === 429 ||
        (response.status === 403 && (response.headers.get('x-ratelimit-remaining') === '0' || response.headers.has('retry-after')));
      const reset = Number(response.headers.get('x-ratelimit-reset')) || undefined;
      throw new GitHubError(limited ? 'GitHub anonymous request limit reached' : 'GitHub HTTP ' + response.status, response.status, limited ? reset : undefined);
    }
    return { data: await response.json(), next: /rel="next"/.test(response.headers.get('link') ?? '') };
  }

  private async pages<T>(path: string): Promise<T[]> {
    const items: T[] = [];
    for (let page = 1; ; page++) {
      const { data, next } = await this.get<T[]>(path + '?per_page=100&page=' + page);
      items.push(...data);
      if (!next) return items;
    }
  }

  private async readTree(repo: string, sha: string): Promise<TreeEntry[]> {
    const base = '/repos/' + repo + '/git/trees/';
    const { data } = await this.get<GitTree>(base + sha + '?recursive=1');
    const project = (entries: TreeEntry[]) => entries.map(({ path, type, sha, mode, size }) => ({ path, type, sha, mode, size }));
    if (!data.truncated) return project(data.tree);

    // Drop the partial traversal and reconstruct from complete immediate trees.
    const entries: TreeEntry[] = [];
    const queue = [{ sha, prefix: '' }];
    for (const directory of queue) {
      const { data: subtree } = await this.get<GitTree>(base + directory.sha);
      if (subtree.truncated) throw new Error('GitHub did not return a complete directory');
      for (const entry of project(subtree.tree)) {
        const path = directory.prefix + entry.path;
        entries.push({ ...entry, path });
        if (entry.type === 'tree') queue.push({ sha: entry.sha, prefix: path + '/' });
      }
    }
    return entries;
  }
}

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

export function searchPaths(snapshot: Snapshot, query: string): readonly TreeEntry[] {
  const needle = query.trim().toLowerCase();
  return needle ? snapshot.entries.filter(entry => entry.path.toLowerCase().includes(needle)) : [];
}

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
