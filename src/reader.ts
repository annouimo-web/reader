import type { Repository, Branch, Commit, Snapshot } from './types.js';
import { createSnapshot } from './snapshot.js';
import { GitHub, GitHubError, normalizeRepository } from './agents/github.js';
import { RepositoryStore } from './agents/store.js';

const fullSHA = /^[0-9a-f]{40}$/i;

/**
 * Core 的公开读取流程。GitHub 为权威来源，缓存仅减少重复请求。
 * 所有版本读取必须指定完整提交 SHA；刷新引用不改变既有快照。
 * 只读公开仓库，不自行轮询，不执行仓库内容。
 */
export class Reader {
  private readonly store: RepositoryStore;
  constructor(fetcher: typeof fetch = globalThis.fetch.bind(globalThis), cacheBytes = 128 * 1024 * 1024, token = '') {
    this.store = new RepositoryStore(new GitHub(fetcher,token), cacheBytes);
  }
  get cache() { return this.store.cache; }
  get authenticated(){return this.store.github.authenticated;}
  get rateLimit(){return this.store.github.rateLimit;}
  get coolingDown(){return this.store.github.coolingDown;}
  setToken(token:string){return this.store.github.setToken(token);}
  refreshRateLimit(){return this.store.github.refreshRateLimit();}

  // 关注账户只导入公开仓库；归档和隐藏策略交给调用方。
  async listRepositories(owner: string, refresh = false): Promise<Repository[]> {
    if (!/^[\w-]+$/.test(owner)) throw new Error('Invalid GitHub owner');
    return this.store.load('owner:'+owner.toLowerCase(),()=>this.store.github.repositories(owner),refresh);
  }

  // 分支是可变引用。显式刷新时重新验证仓库公开性。
  async listBranches(repository: string, refresh = false): Promise<Branch[]> {
    const repo = normalizeRepository(repository);
    await this.ensurePublic(repo, refresh);
    return this.store.load(this.store.key(repo,'branches'),()=>this.store.github.branches(repo),refresh,repo);
  }

  // 检查分支最新提交；不自动替换正在阅读的快照。
  async resolveBranch(repository: string, branch: string): Promise<string> {
    const repo = normalizeRepository(repository);
    await this.ensurePublic(repo, true);
    try{
      const head=await this.store.github.branchHead(repo,branch);
      this.store.assertAccessible(repo);
      return head;
    }catch(error){
      if(error instanceof GitHubError&&error.publicDenied)await this.store.revoke(repo);
      throw error;
    }
  }

  // 先验证访问，再取得固定提交及其完整目录，文件按需读取。
  async open(repository: string, commit: string): Promise<Snapshot> {
    const repo = normalizeRepository(repository);
    if (!fullSHA.test(commit)) throw new Error('A full commit SHA is required');
    await this.ensurePublic(repo);
    const epoch = this.store.epoch(repo);
    const revision = await this.store.load(this.store.key(repo,'commit:'+commit),
      ()=>this.store.github.commit(repo,commit),false,repo);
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
    await this.ensurePublic(repo);
    return this.store.load(this.store.key(repo,'history:v2:'+start+':'+page),
      ()=>this.store.github.history(repo,start,page),false,repo);
  }

  // 运行状态独立于固定阅读快照，不缓存、不轮询；复用认证、公开性检查与限流。
  async repositoryActions(repository:string) {
    const repo=normalizeRepository(repository);
    await this.ensurePublic(repo,true);
    try {
      const {data}=await this.store.github.get<{workflow_runs:{id:number;name:string;head_branch:string|null;status:string;conclusion:string|null;updated_at:string}[]}>('/repos/'+repo+'/actions/runs?per_page=10');
      return data.workflow_runs;
    }catch(error){
      if(error instanceof GitHubError&&error.publicDenied)await this.store.revoke(repo);
      throw error;
    }
  }
  async repositoryPages(repository:string) {
    const repo=normalizeRepository(repository);
    await this.ensurePublic(repo,true);
    try {
      const {data}=await this.store.github.get<{html_url:string;status:string|null}>('/repos/'+repo+'/pages');
      const url=new URL(data.html_url);
      if(!['https:','http:'].includes(url.protocol)||url.username||url.password)throw new Error('Invalid Pages URL');
      return {url:url.href,status:data.status};
    }catch(error){
      if(error instanceof GitHubError&&error.publicDenied)await this.store.revoke(repo);
      throw error;
    }
  }

  /** 公开性确认可以缓存，但显式刷新必须重新询问 GitHub。
   * 明确不可访问或仓库迁移时撤销读取、清理旧缓存；临时限流和网络错误不清缓存。
   * 撤销后的旧快照永久失效，重新确认公开后也必须重新打开。 */
  private async ensurePublic(repo:string,refresh=false):Promise<void> {
    if(!refresh)this.store.assertAccessible(repo);
    await this.store.load(this.store.key(repo,'public'),async()=>{
      try{
        const data=await this.store.github.repository(repo);
        if(data.private||data.visibility!=='public')throw new GitHubError('Repository is not public (404)',404);
        if(data.full_name.toLowerCase()!==repo)throw new GitHubError('Repository has moved',404);
      }catch(error){
        if(error instanceof GitHubError&&[404,410,451].includes(error.status))await this.store.revoke(repo);
        throw error;
      }
      this.store.restore(repo);
      return true;
    },refresh);
    this.store.assertAccessible(repo);
  }

  /** 前端遇到读取失败时，区分暂时故障与已确认的公开访问撤销。 */
  isAccessible(repository: string): boolean {
    return this.store.isAccessible(repository);
  }
}
