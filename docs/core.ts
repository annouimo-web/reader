/**
 * Core 接口设计草案（非运行实现）。
 * 已确认的是职责、数据语义与调用方式；名称、签名、类型细节可随验证调整。
 * 仅支持公开仓库；初版匿名访问，不建设凭证管理或私有仓库机制。
 * 异常类型、实际包构建配置及完整静态快照格式待定。
 * website 通过 npm Git 依赖固定 Reader 提交；包名暂用 @annouimo-web/reader。
 * Core 不依赖 website，真实前端接入与浏览器测试由 website 维护。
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
  // 原始字节；读取前检查对象类型和大小，避免无界下载。
  // 普通文件与符号链接内容不执行，子模块不自动展开。
  readFile(path: string): Promise<Uint8Array>;
}

// 只解析仓库内相对路径；外部 URL、锚点交互由前端处理。
// 路径不得逃出仓库根目录；具体 URL 编码及异常契约待实现验证。
export declare function resolvePath(
  fromFile: string,
  relativePath: string,
): string | undefined;

export async function readResourceExample(snapshot: Snapshot) {
  // Markdown 正文与引用资源必须来自同一固定提交。
  const text = new TextDecoder("utf-8", { fatal: true }).decode(
    await snapshot.readFile("experiment/README.md"),
  );
  const path = resolvePath("experiment/README.md", "images/result.svg");
  const image = path ? await snapshot.readFile(path) : undefined;
  return { text, image };
}

// 文件名及路径搜索仅使用现有目录条目，不下载正文。
export declare function searchPaths(
  snapshot: Snapshot,
  query: string,
): readonly TreeEntry[];

// 前端负责类型判断与安全呈现：
// Markdown（渲染/源码）、代码和文本（高亮/纯文本）、图片（隔离显示）。
// HTML 只读源码，SVG 不直接注入 DOM，Markdown 内嵌 HTML 安全处理。
// PDF、其他二进制和超限文件：展示元信息及固定版本的 GitHub 入口。
// 初版不建立全文索引，不执行仓库内容。
// 文件大小限额按资源类型设置并验证，具体数值尚未确定。

// 最小示意类型，尚非完整的 GitHub 数据契约。
export interface Repository {
  readonly fullName: string;
  readonly defaultBranch: string;
  readonly archived: boolean;
}
export interface Branch {
  readonly name: string;
  readonly commit: string;
}

// 提交历史按需分页；从确定的起始提交浏览，避免分支更新时翻页混乱。
// 具体分页参数、提交元数据随实际 API 验证调整。
export interface Commit {
  readonly sha: string;
  readonly message: string;
}
export interface CommitPage {
  readonly commits: readonly Commit[];
  readonly next?: string;
}

// 可重建数据的管理入口；不包含任何用户偏好。
// 容量由 Core 管理，优先淘汰最久未访问的内容；具体上限待验证。
export interface Cache {
  usage(): Promise<number>; // 估算本应用缓存字节数
  clear(): Promise<void>;
  clearRepository(repo: string): Promise<void>;
}

export interface Reader {
  readonly cache: Cache;
  // 仅返回公开仓库；默认匿名请求 GitHub。
  // 普通读取优先使用已有数据，缓存缺失时获取。
  listRepositories(owner: string): Promise<readonly Repository[]>;
  listBranches(repo: string): Promise<readonly Branch[]>;

  // 显式刷新可变数据；不在普通读取后暗中改变已返回结果。
  refreshRepositories(owner: string): Promise<readonly Repository[]>;
  refreshBranches(repo: string): Promise<readonly Branch[]>;

  // resolve 检查远程版本；open 将公开仓库的分支或提交固定为 Snapshot。
  // 不允许借助令牌读取私有仓库；刷新确认不公开或不可访问时停止读取、清除缓存。
  // ref 的具体表示及歧义处理待确定。
  resolve(repo: string, ref: string): Promise<string>;
  open(repo: string, ref: string): Promise<Snapshot>;
  listCommits(repo: string, startCommit: string, cursor?: string): Promise<CommitPage>;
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

// 以下状态由前端持有，而不是 Core 的全局状态。
// branch 是追踪对象，commit 是实际阅读版本，历史阅读不改变追踪分支。
export interface ReadingState {
  repository: string;
  branch: string;
  commit: string;
  path: string;
}

// 每个仓库/分支可在本地保存一个用户主动指定的比较基准。
// 仅是 Git SHA，不是审核通过状态，不自动推进，不写回 GitHub。
export interface ReviewBaseline {
  repository: string;
  branch: string;
  commit: string;
}

// 前端保存于 localStorage，与 IndexedDB 可重建缓存分离。
export interface Settings {
  owners: string[];
  hiddenRepositories: string[];
  showArchived: boolean; // 默认 false
  reviewBaselines: ReviewBaseline[];
  lastReading?: ReadingState;
}

// 关注所有者后默认导入全部公开仓库；前端只处理显示例外。
export function visibleRepositories(
  repositories: readonly Repository[],
  settings: Settings,
) {
  return repositories.filter(repo =>
    (settings.showArchived || !repo.archived) &&
    !settings.hiddenRepositories.includes(repo.fullName)
  );
}

export async function clearCacheExample(reader: Reader) {
  await reader.cache.clear();
  // 不修改 Settings；重新获取数据后尽量恢复上次位置。
}

// 临时网络故障、限额耗尽时保留最后一次成功数据，向前端报告失败。
// 已缓存内容可在应用可访问时继续阅读；不保证离线启动或整仓完整。
// 确认仓库不再公开/可访问时使相关 Snapshot 失效并清除缓存；
// 不把任意单次文件 404 或暂时请求失败直接认定为仓库不可访问。

export interface FileChange {
  readonly path: string;
  readonly type: "added" | "deleted" | "modified";
  readonly before?: TreeEntry;
  readonly after?: TreeEntry;
}

// 同仓库任意两个固定提交的净变化，不要求祖先关系。
// 比较路径、对象类型、SHA 与 mode；目录变化可从条目派生。
// 初版不要求重命名识别，不下载正文，不按提交逐次累加变化。
export declare function compare(
  baseline: Snapshot,
  current: Snapshot,
): readonly FileChange[];

export async function reviewExample(
  reader: Reader,
  current: Snapshot,
  baseline: ReviewBaseline,
) {
  // 基准为同一仓库中已记录的提交，不是每次重新解析的分支名。
  if (baseline.repository !== current.repository) {
    throw new Error("Comparison requires the same repository");
  }
  const before = await reader.open(current.repository, baseline.commit);
  const changes = compare(before, current);
  // 前端将变化映射到工程目录；仅打开变化文件时才读取相应正文。
  return { before, current, changes };
}

/**
 * 内部职责（非固定目录划分）：
 * - 仓库与版本：列表、引用解析、固定提交。
 * - Snapshot：真实目录条目与按路径读文件。
 * - 数据获取：GitHub 请求与缓存分离，便于独立测试。
 *
 * 可变列表/引用：读取缓存，显式刷新。
 * 不可变提交/树/blob：仓库内按 SHA 复用，不设内容有效期。
 * 仓库公开性可变，不等同于 Git 对象的不可变性；不得用缓存绕过已知的访问变化。
 * 先测匿名限额；仅当实际不足时考虑无额外权限的公开仓库只读 PAT。
 * 不预建定时器、全仓库同步、通用插件或数据源注册机制。
 *
 * 静态构建产物可以提供相同的 Snapshot 阅读能力，
 * 无须实现运行时认证、仓库发现和分支刷新。
 */
