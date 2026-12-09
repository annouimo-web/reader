/**
 * Core 接口设计草案（非运行实现）。
 * 已确认的是职责、数据语义与调用方式；名称、签名、类型细节可随验证调整。
 * 不在此设计认证生命周期、异常类型、跨仓库依赖或完整静态快照格式。
 */

export interface TreeEntry {
  readonly path: string;
  readonly type: "blob" | "tree" | "commit"; // commit 表示 Git 子模块
  readonly sha: string;
  readonly mode: string; // 保留普通文件、可执行文件、符号链接等 Git 语义
  readonly size?: number;
}

// 平铺列表是真实目录结构；嵌套树和路径索引可按需派生，不重复持久化。
// 视觉上的目录链合并、agents 弱化和辅助文件分类由前端处理。
export interface Snapshot {
  readonly repository: string;
  readonly commit: string; // 固定提交，不随分支指向变化
  readonly entries: readonly TreeEntry[];
  readFile(path: string): Promise<Uint8Array>; // 原始字节；正文按需加载
}

// 最小示意类型，尚非完整的 GitHub 数据契约。
export interface Repository {
  readonly fullName: string;
  readonly defaultBranch: string;
}
export interface Branch {
  readonly name: string;
  readonly commit: string;
}

export interface Reader {
  // 普通读取优先使用已有数据，缓存缺失时获取。
  listRepositories(owner: string): Promise<readonly Repository[]>;
  listBranches(repo: string): Promise<readonly Branch[]>;

  // 显式刷新可变数据；不在普通读取后暗中改变已返回结果。
  refreshRepositories(owner: string): Promise<readonly Repository[]>;
  refreshBranches(repo: string): Promise<readonly Branch[]>;

  // resolve 检查远程版本；open 将分支或提交固定为一个 Snapshot。
  // ref 的具体表示及歧义处理待确定。
  resolve(repo: string, ref: string): Promise<string>;
  open(repo: string, ref: string): Promise<Snapshot>;
}

// 高层调用示例：调用者决定读取和刷新时机，Core 隐藏网络与缓存细节。
export async function readExample(reader: Reader) {
  const repositories = await reader.listRepositories("annouimo-web");
  const repo = "annouimo-web/website";
  const branches = await reader.listBranches(repo);
  const snapshot = await reader.open(repo, "dev");

  // 完整真实目录结构已在内存，展开目录不需再次请求。
  const entries = snapshot.entries;
  const bytes = await snapshot.readFile("README.md");
  const text = new TextDecoder().decode(bytes);

  return { repositories, branches, snapshot, entries, text };
}

export async function checkUpdate(reader: Reader, snapshot: Snapshot, branch: string) {
  const latest = await reader.resolve(snapshot.repository, branch);
  // 只发现变化；不替换正在阅读的 Snapshot。
  return latest === snapshot.commit ? undefined : latest;
}

export async function acceptUpdate(reader: Reader, snapshot: Snapshot, latest: string) {
  // 用户确认后才打开新版本，前端负责恢复路径。
  return reader.open(snapshot.repository, latest);
}

/**
 * 内部职责（非固定目录划分）：
 * - 仓库与版本：列表、引用解析、固定提交。
 * - Snapshot：真实目录条目与按路径读文件。
 * - 数据获取：GitHub 请求与缓存分离，便于独立测试。
 *
 * 可变列表/引用：读取缓存，显式刷新。
 * 不可变提交/树/blob：仓库内按 SHA 复用，不设内容有效期。
 * 私有数据必须经过权限边界，不能凭 SHA 命中绕过授权。
 * 不预建定时器、全仓库同步、通用插件或数据源注册机制。
 *
 * 静态构建产物可以提供相同的 Snapshot 阅读能力，
 * 无须实现运行时认证、仓库发现和分支刷新。
 */
