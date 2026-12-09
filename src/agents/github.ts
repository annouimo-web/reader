import type { TreeEntry } from '../types.js';
export class GitHubError extends Error {
  constructor(message: string, readonly status: number, readonly reset?: number) {
    super(message);
  }
}

const api = 'https://api.github.com';
export type GitRepository = { full_name: string; default_branch: string; archived: boolean; private: boolean; visibility: string };
export type GitBranch = { name: string; commit: { sha: string } };
export type GitCommit = { sha: string; parents: { sha: string }[]; commit: { message: string; tree: { sha: string }; committer?: { date?: string }; author?: { name?: string; date?: string } } };
export type GitTree = { truncated: boolean; tree: TreeEntry[] };


export function normalizeRepository(repository: string): string {
    if (!/^[\w-]+\/[\w.-]+$/.test(repository) || /\/\.{1,2}$/.test(repository)) throw new Error('Invalid GitHub repository');
    return repository.toLowerCase();
  }


export class GitHub {
  constructor(private readonly fetcher: typeof fetch) {}
  async get<T>(path: string): Promise<{ data: T; next: boolean }> {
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

  async pages<T>(path: string): Promise<T[]> {
    const items: T[] = [];
    for (let page = 1; ; page++) {
      const { data, next } = await this.get<T[]>(path + '?per_page=100&page=' + page);
      items.push(...data);
      if (!next) return items;
    }
  }


  async readTree(repo: string, sha: string): Promise<TreeEntry[]> {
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
