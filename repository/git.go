package repository

// 系统 Git 是 Reader 唯一的 Git 实现，也是必要的运行依赖。
// 缺少 Git 或版本不满足要求时给出明确提示，不内置 Git，
// 不引入 go-git、libgit2 或通过 GitHub API 回退读取。
// 首版不依赖 GitHub API，不建设所有者发现、关注、Actions、Pages、
// PAT 管理或 API 限额设施；Git 访问使用系统 Git 的认证能力。
//
// 目录、对象、引用、历史与差异交给 Git；只封装实际需要的命令。
// 通过参数调用，不拼接 Shell 命令。处理必要的取消、错误与安全边界；
// 不执行仓库内容，也不启用不必要的外部差异程序或过滤器。
