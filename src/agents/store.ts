import { ReaderCache } from './cache.js';
import { GitHub, GitHubError, normalizeRepository } from './github.js';

/** Repository-scoped cache and access epochs. Old snapshots cannot survive a confirmed revocation. */
export class RepositoryStore {
  readonly cache: ReaderCache;
  private readonly pending = new Map<string, Promise<unknown>>();
  private readonly revoked = new Map<string, number>();
  private readonly blocked = new Set<string>();
  constructor(readonly github: GitHub, cacheBytes: number) {
    this.cache = new ReaderCache(cacheBytes);
  }
  epoch(repo: string) { return this.revoked.get(repo); }
  checkEpoch(repo: string, epoch: number | undefined) {
    this.assertAccessible(repo);
    if (epoch !== this.epoch(repo)) throw new Error('Repository access changed');
  }
  key(repo: string, item: string): string {
    return 'repo:' + repo + ':' + item;
  }

  isAccessible(repository: string): boolean {
    return !this.blocked.has(normalizeRepository(repository));
  }

  assertAccessible(repo: string): void {
    if (this.blocked.has(repo)) throw new GitHubError('Repository is no longer publicly accessible', 404);
  }

  async revoke(repo:string) {
    this.blocked.add(repo);
    this.revoked.set(repo,(this.revoked.get(repo)??0)+1);
    await this.cache.clearRepository(repo);
  }
  restore(repo:string) { this.blocked.delete(repo); }

  async load<T>(key: string, fetch: () => Promise<T>, refresh = false, repo?: string): Promise<T> {
    const version = repo && this.revoked.get(repo);
    const authentication=this.github.version;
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
      let value:T;
      try{value=await fetch();}
      catch(error){
        if(repo&&authentication===this.github.version&&error instanceof GitHubError&&error.publicDenied)await this.revoke(repo);
        throw error;
      }
      if(authentication!==this.github.version)throw new Error('GitHub authentication changed; retry the request');
      check();
      await this.cache.put(key, value).catch(() => {});
      check();
      return value;
    })();
    this.pending.set(key, operation);
    try { return await operation; }
    finally { this.pending.delete(key); }
  }


  async readBlob(repo: string, sha: string): Promise<Uint8Array> {
    const blob = await this.load(this.key(repo, 'blob:' + sha), async () =>
      (await this.github.get<{ content: string; encoding: string }>('/repos/' + repo + '/git/blobs/' + sha)).data, false, repo);
    if (blob.encoding !== 'base64') throw new Error('Unsupported blob encoding');
    return Uint8Array.from(atob(blob.content.replace(/\s/g, '')), c => c.charCodeAt(0));
  }
}
