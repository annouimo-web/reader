import type { Repository, Branch, Commit, Snapshot } from './types.js';
import { createSnapshot } from './snapshot.js';
import { GitHub, normalizeRepository, type GitRepository, type GitBranch, type GitCommit } from './agents/github.js';
import { RepositoryStore } from './agents/store.js';

const fullSHA = /^[0-9a-f]{40}$/i;

/**
 * Core 的公开读取流程。GitHub 为权威来源，缓存仅减少重复请求。
 * 所有版本读取必须指定完整提交 SHA；刷新引用不改变既有快照。
 * 只读公开仓库，不自行轮询，不执行仓库内容。
 */
export class Reader {
  private readonly store: RepositoryStore;
  constructor(fetcher: typeof fetch = globalThis.fetch.bind(globalThis), cacheBytes = 32 * 1024 * 1024) {
    this.store = new RepositoryStore(new GitHub(fetcher), cacheBytes);
  }
  get cache() { return this.store.cache; }

  // 关注账户只导入公开仓库；归档和隐藏策略交给调用方。
  async listRepositories(owner: string, refresh = false): Promise<Repository[]> {
    if (!/^[\w-]+$/.test(owner)) throw new Error('Invalid GitHub owner');
    return this.store.load('owner:' + owner.toLowerCase(), async () => {
      const data = await this.store.github.pages<GitRepository>('/users/' + owner + '/repos');
      return data.filter(repo => !repo.private && repo.visibility === 'public').map(repo => ({
        fullName: repo.full_name.toLowerCase(), defaultBranch: repo.default_branch, archived: repo.archived,
      }));
    }, refresh);
  }

  // 分支是可变引用。显式刷新时重新验证仓库公开性。
  async listBranches(repository: string, refresh = false): Promise<Branch[]> {
    const repo = normalizeRepository(repository);
    await this.store.publicRepository(repo, refresh);
    return this.store.load(this.store.key(repo, 'branches'), async () =>
      (await this.store.github.pages<GitBranch>('/repos/' + repo + '/branches'))
        .map(branch => ({ name: branch.name, commit: branch.commit.sha })), refresh, repo);
  }

  // 检查分支最新提交；不自动替换正在阅读的快照。
  async resolveBranch(repository: string, branch: string): Promise<string> {
    const repo = normalizeRepository(repository);
    await this.store.publicRepository(repo, true);
    const { data } = await this.store.github.get<GitBranch>('/repos/' + repo + '/branches/' + encodeURIComponent(branch));
    this.store.assertAccessible(repo);
    return data.commit.sha;
  }

  // 先验证访问，再取得固定提交及其完整目录，文件按需读取。
  async open(repository: string, commit: string): Promise<Snapshot> {
    const repo = normalizeRepository(repository);
    if (!fullSHA.test(commit)) throw new Error('A full commit SHA is required');
    await this.store.publicRepository(repo);
    const epoch = this.store.epoch(repo);
    const revision = await this.store.load(this.store.key(repo, 'commit:' + commit), async () =>
      (await this.store.github.get<GitCommit>('/repos/' + repo + '/commits/' + commit)).data, false, repo);
    const tree = revision.commit.tree.sha;
    const entries = await this.store.load(this.store.key(repo, 'tree:' + tree),
      () => this.store.github.readTree(repo, tree), false, repo);
    return createSnapshot(this.store, repo, revision.sha, entries, epoch);
  }

  /** 按固定起点分页读取历史，保留真实父提交顺序。
   * 旧缓存缺少父关系，因此使用独立的 v2 历史键。 */
  async listCommits(repository: string, start: string, page = 1): Promise<{ commits: Commit[]; next?: number }> {
    const repo = normalizeRepository(repository);
    if (!fullSHA.test(start) || !Number.isSafeInteger(page) || page < 1) throw new Error('Invalid history cursor');
    await this.store.publicRepository(repo);
    return this.store.load(this.store.key(repo, 'history:v2:' + start + ':' + page), async () => {
      const { data, next } = await this.store.github.get<GitCommit[]>('/repos/' + repo + '/commits?sha=' + start + '&per_page=25&page=' + page);
      return { commits: data.map(item => {
        if (!Array.isArray(item.parents)) throw new Error('GitHub did not return commit parents');
        return { sha: item.sha, message: item.commit.message, parents: item.parents.map(parent => parent.sha),
          date: item.commit.committer?.date ?? item.commit.author?.date, author: item.commit.author?.name };
      }), next: next ? page + 1 : undefined };
    }, false, repo);
  }

  /** 前端遇到读取失败时，区分暂时故障与已确认的公开访问撤销。 */
  isAccessible(repository: string): boolean {
    return this.store.isAccessible(repository);
  }
}
