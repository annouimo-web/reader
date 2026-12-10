type Row = { key: string; value: unknown; size: number; touched: number };

function request<T>(operation: IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    operation.onsuccess = () => resolve(operation.result);
    operation.onerror = () => reject(operation.error);
  });
}

/** Public data only. Store access times separately from Git object identity. */
export class ReaderCache {
  private readonly memory = new Map<string, Row>();
  private readonly database?: Promise<IDBDatabase | undefined>;

  constructor(private readonly limit: number) {
    if (typeof indexedDB !== 'undefined') {
      const opening = indexedDB.open('annouimo-reader', 1);
      opening.onupgradeneeded = () => opening.result.createObjectStore('objects', { keyPath: 'key' });
      this.database = request(opening).catch(() => undefined);
    }
  }

  private async transaction<T>(work: (store: IDBObjectStore) => Promise<T>, fallback: () => T): Promise<T> {
    const database = await this.database;
    if (!database) return fallback();
    const transaction = database.transaction('objects', 'readwrite');
    const committed = new Promise<void>((resolve, reject) => {
      transaction.oncomplete = () => resolve();
      transaction.onabort = () => reject(transaction.error);
    });
    const [result] = await Promise.all([work(transaction.objectStore('objects')), committed]);
    return result;
  }

  async get<T>(key: string): Promise<T | undefined> {
    return this.transaction(async store => {
      const row: Row | undefined = await request(store.get(key));
      if (row) await request(store.put({ ...row, touched: Date.now() }));
      return row?.value as T | undefined;
    }, () => {
      const row = this.memory.get(key);
      if (row) row.touched = Date.now();
      return row?.value as T | undefined;
    });
  }

  async put(key: string, value: unknown): Promise<void> {
    const size = new TextEncoder().encode(JSON.stringify(value)).byteLength;
    if (size > this.limit) return;
    const row = { key, value, size, touched: Date.now() };
    const evict = (rows: Row[]) => {
      let total = rows.reduce((sum, item) => sum + item.size, 0);
      const removed: string[] = [];
      for (const item of rows.sort((a, b) => a.touched - b.touched)) {
        if (total <= this.limit) break;
        if (item.key === key) continue;
        removed.push(item.key);
        total -= item.size;
      }
      return removed;
    };
    await this.transaction(async store => {
      await request(store.put(row));
      for (const old of evict(await request(store.getAll()))) store.delete(old);
    }, () => {
      this.memory.set(key, row);
      for (const old of evict([...this.memory.values()])) this.memory.delete(old);
    });
  }

  get capacity(){return this.limit;}

  /** 统计或清理截止时刻之前最后访问的可重建对象，不修改阅读设置。 */
  private async olderThan(cutoff:number,remove:boolean):Promise<number>{
    if(!Number.isFinite(cutoff))throw new Error('Invalid cache cutoff');
    const old=(row:Row)=>row.touched<cutoff;
    return this.transaction(async store=>{
      const rows=(await request(store.getAll())).filter(old);
      if(remove)for(const row of rows)await request(store.delete(row.key));
      return rows.reduce((total,row)=>total+row.size,0);
    },()=>{
      let bytes=0;
      for(const [key,row] of this.memory)if(old(row)){bytes+=row.size;if(remove)this.memory.delete(key);}
      return bytes;
    });
  }
  usageBefore(cutoff:number){return this.olderThan(cutoff,false);}
  clearBefore(cutoff:number){return this.olderThan(cutoff,true);}

  async usage(): Promise<number> {
    const sum = (rows: Row[]) => rows.reduce((total, item) => total + item.size, 0);
    return this.transaction(async store => sum(await request(store.getAll())), () => sum([...this.memory.values()]));
  }

  async clear(): Promise<void> {
    await this.transaction(async store => { await request(store.clear()); }, () => this.memory.clear());
  }

  async clearRepository(repository: string): Promise<void> {
    const prefix = 'repo:' + repository.toLowerCase() + ':';
    await this.transaction(async store => {
      for (const key of await request(store.getAllKeys())) {
        if (String(key).startsWith(prefix)) store.delete(key);
      }
    }, () => {
      for (const key of this.memory.keys()) if (key.startsWith(prefix)) this.memory.delete(key);
    });
  }
}
