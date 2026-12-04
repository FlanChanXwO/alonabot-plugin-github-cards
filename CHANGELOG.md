# Changelog

## [Unreleased]

### Changed / 变更

- 适配专用回调 Context 与 SDK 分类包，源码依赖固定到 Core 提交 `eb43c618edc2`。
- Use dedicated callback Context types and SDK category packages, with source builds pinned to Core commit `eb43c618edc2`.

## [0.1.2] - 2026-11-26

- 自动链接卡片独立发图，避免套用平台回复的 @、引用和前缀。

## [0.1.1] - 2026-11-26

- 修复与通用消息插件同时启用时，粘贴 GitHub 链接不自动发送卡片的问题。
- 在 Core 侧预筛 GitHub 链接，普通消息不进入卡片路由。

## [0.1.0] - 2026-11-26

- 发送 GitHub 原生仓库、Issue 和 PR 链接卡片。
- 查询 Issue、PR、README 和 API 限额，支持会话默认仓库。
- 按会话订阅 GitHub 更新，支持轮询与签名 Webhook。
