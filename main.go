package main

// Reader 是独立的原生桌面应用。
// 使用 Go、MyGo 原生 UI 与系统 Git，不引入 WebView 或 JavaScript 运行时。
// 应用启动时尽量少做工作；没有实际阅读请求时，不主动访问网络。
// 旧版 Web 实现不进入新应用的运行时。
