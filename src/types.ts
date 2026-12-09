/** Git 树的一项：路径和对象身份，不含正文。 */
export interface TreeEntry {
  path: string;
  type: 'tree' | 'blob' | 'commit';
  sha: string;
  mode: string;
  size?: number;
}

/** 固定提交的完整目录与按需文件读取能力。 */
export interface Snapshot {
  readonly repository: string;
  readonly commit: string;
  readonly entries: readonly TreeEntry[];
  readFile(path: string, maxBytes?: number): Promise<Uint8Array>;
}

export type Repository = { fullName: string; defaultBranch: string; archived: boolean };
export type Branch = { name: string; commit: string };
/** 父提交顺序来自 GitHub；缺失日期或作者不影响拓扑。 */
export type Commit = { sha: string; message: string; parents: string[]; date?: string; author?: string };
export type FileChange = { path: string; type: 'added' | 'deleted' | 'modified'; before?: TreeEntry; after?: TreeEntry };

