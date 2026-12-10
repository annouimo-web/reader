import type { TreeEntry, Repository, Branch, Commit } from '../types.js';
export class GitHubError extends Error {
  constructor(message: string, readonly status: number, readonly reset?: number, readonly limited = false, readonly publicDenied = false) {
    super(message);
  }
}

const api = 'https://api.github.com';
export type RateLimit = { limit:number; remaining:number; reset:number };
const integer=(value:string|null)=>value!==null&&/^\d+$/.test(value)?Number(value):undefined;
const normalizeToken=(value:string)=>{const token=value.trim();if(token&&!/^[A-Za-z0-9_]+$/.test(token))throw new Error('Invalid GitHub Token format');return token;};
export type GitRepository = { full_name: string; default_branch: string; archived: boolean; private: boolean; visibility: string };
export type GitBranch = { name: string; commit: { sha: string } };
export type GitCommit = { sha: string; parents: { sha: string }[]; commit: { message: string; tree: { sha: string }; committer?: { date?: string }; author?: { name?: string; date?: string } } };
export type GitTree = { truncated: boolean; tree: TreeEntry[] };


export function normalizeRepository(repository: string): string {
    if (!/^[\w-]+\/[\w.-]+$/.test(repository) || /\/\.{1,2}$/.test(repository)) throw new Error('Invalid GitHub repository');
    return repository.toLowerCase();
  }


export class GitHub {
  private token:string;
  private generation=0;
  private quota?:RateLimit;
  private blockedUntil=0;
  private rejected=false;
  constructor(private readonly fetcher: typeof fetch, token='') { this.token=normalizeToken(token); }
  get authenticated(){return !!this.token;}
  get version(){return this.generation;}
  get rateLimit(){return this.quota?{...this.quota}:undefined;}
  get coolingDown(){return this.rejected||Date.now()/1000<this.blockedUntil||!!this.quota&&this.quota.remaining===0&&Date.now()/1000<this.quota.reset;}
  // 验证候选凭证后才替换；失败时保留当前认证与缓存。
  async setToken(value:string) {
    const token=normalizeToken(value);
    const candidate=new GitHub(this.fetcher,token);
    if(token)await candidate.refreshRateLimit();
    this.token=token;this.generation++;this.quota=candidate.quota;this.blockedUntil=0;this.rejected=false;
  }
  async refreshRateLimit(){
    const {data}=await this.request<{resources?:{core?:RateLimit}}>('/rate_limit',true);
    const q=data.resources?.core;
    if(q&&[q.limit,q.remaining,q.reset].every(Number.isSafeInteger))this.updateQuota(q);
    return this.rateLimit;
  }
  private updateQuota(q:RateLimit){
    if(!this.quota||q.reset>this.quota.reset)this.quota=q;
    else if(q.reset===this.quota.reset)this.quota={...q,remaining:Math.min(q.remaining,this.quota.remaining)};
  }
  private limitError(reset?:number){
    return new GitHubError('GitHub request limit reached',429,reset,true);
  }
  private assertGeneration(generation:number){if(generation!==this.generation)throw new Error('GitHub authentication changed; retry the request');}
  async repositories(owner:string):Promise<Repository[]> {
    const data=await this.pages<GitRepository>('/users/'+owner+'/repos');
    return data.filter(repo=>!repo.private&&repo.visibility==='public').map(repo=>({
      fullName:repo.full_name.toLowerCase(),defaultBranch:repo.default_branch,archived:repo.archived,
    }));
  }
  async repository(repo:string) {
    return (await this.get<GitRepository>('/repos/'+repo)).data;
  }
  async branches(repo:string):Promise<Branch[]> {
    return (await this.pages<GitBranch>('/repos/'+repo+'/branches'))
      .map(branch=>({name:branch.name,commit:branch.commit.sha}));
  }
  async branchHead(repo:string,branch:string):Promise<string> {
    return (await this.get<GitBranch>('/repos/'+repo+'/branches/'+encodeURIComponent(branch))).data.commit.sha;
  }
  async commit(repo:string,sha:string) {
    return (await this.get<GitCommit>('/repos/'+repo+'/commits/'+sha)).data;
  }
  async history(repo:string,start:string,page:number):Promise<{commits:Commit[];next?:number}> {
    const {data,next}=await this.get<GitCommit[]>('/repos/'+repo+'/commits?sha='+start+'&per_page=25&page='+page);
    return {commits:data.map(item=>{
      if(!Array.isArray(item.parents))throw new Error('GitHub did not return commit parents');
      return {sha:item.sha,message:item.commit.message,parents:item.parents.map(parent=>parent.sha),
        date:item.commit.committer?.date??item.commit.author?.date,author:item.commit.author?.name};
    }),next:next?page+1:undefined};
  }

  async get<T>(path: string): Promise<{ data: T; next: boolean }> {
    const generation=this.generation;
    // 缓存的公开性不能作为带凭证访问新 Git 对象的授权依据。
    // 每次真实仓库数据请求前用当前认证读取元数据；私有、迁移或消失均禁止读取。
    const match=/^\/repos\/([\w-]+\/[\w.-]+)\//.exec(path);
    if(this.authenticated&&match){
      const repo=match[1].toLowerCase();
      try{
        const {data}=await this.request<GitRepository>('/repos/'+repo);
        if(data.private||data.visibility!=='public'||data.full_name.toLowerCase()!==repo)
          throw new GitHubError('Repository is not public (404)',404,undefined,false,true);
      }catch(error){
        if(error instanceof GitHubError&&[404,410,451].includes(error.status))
          throw new GitHubError('Repository is no longer publicly accessible ('+error.status+')',error.status,undefined,false,true);
        throw error;
      }
      this.assertGeneration(generation);
    }
    return this.request<T>(path);
  }

  private async request<T>(path:string, quotaProbe=false):Promise<{data:T;next:boolean}>{
    const generation=this.generation;
    const now=Date.now()/1000;
    if(this.rejected)throw new GitHubError('GitHub Token is invalid or expired (401)',401);
    if(now<this.blockedUntil)throw this.limitError(this.blockedUntil);
    if(!quotaProbe&&this.quota?.remaining===0&&now<this.quota.reset)throw this.limitError(this.quota.reset);
    const headers:Record<string,string>={Accept:'application/vnd.github+json'};
    if(this.token)headers.Authorization='Bearer '+this.token;
    const response=await this.fetcher(api+path,{credentials:'omit',headers,redirect:this.token?'error':'follow',signal:AbortSignal.timeout(20_000)});
    this.assertGeneration(generation);
    const limit=integer(response.headers.get('x-ratelimit-limit')),remaining=integer(response.headers.get('x-ratelimit-remaining')),reset=integer(response.headers.get('x-ratelimit-reset'));
    if(limit!==undefined&&remaining!==undefined&&reset!==undefined&&(!response.headers.get('x-ratelimit-resource')||response.headers.get('x-ratelimit-resource')==='core'))this.updateQuota({limit,remaining,reset});
    if(!response.ok){
      if(response.status===401&&this.authenticated){this.rejected=true;throw new GitHubError('GitHub Token is invalid or expired (401)',401);}
      const retry=integer(response.headers.get('retry-after'));
      let secondary=false;
      if(response.status===403&&remaining!==0&&retry===undefined){
        const body=await response.json().catch(()=>null) as {message?:unknown}|null;
        this.assertGeneration(generation);
        secondary=typeof body?.message==='string'&&/secondary rate limit|abuse detection/i.test(body.message);
      }
      const limited=response.status===429||response.status===403&&(remaining===0||retry!==undefined||secondary);
      if(limited){
        const until=retry!==undefined?Math.ceil(now)+retry:remaining===0&&reset&&reset>now?reset:Math.ceil(now)+60;
        this.blockedUntil=Math.max(this.blockedUntil,until);
        throw this.limitError(until);
      }
      throw new GitHubError('GitHub HTTP '+response.status,response.status);
    }
    const data=await response.json() as T;
    this.assertGeneration(generation);
    return {data,next:/rel="next"/.test(response.headers.get('link')??'')};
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
