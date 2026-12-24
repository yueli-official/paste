# paste.yuelili.com 依赖与会话升级

2026-12-24 北京时间 22:01:26 完成 [生产切换](https://paste.yuelili.com/)。中央登录有效时，公开页可以无交互建立本站会话。账户凭据与本站会话仍分别保存。

## 制品和验证

- 产品提交 `91022d15da7b3ee7c27aa939f9ebb2c68dcfdc39`，Workspace `33b469b`。来源归档 SHA-256 为 `b103ab6a2cf8601ec05caaaba89f824622540a3b8deaf6d711921d41253a6d37`。
- Web 包 SHA-256 为 `7b8623bf491a4595f8274088ccee039ff9c22d8d85d3e888c86f8e6c5e63a548`，配套 API 包 SHA-256 为 `28d247e295bd5cdd1a4a3312f98a4d37237d50232197f5daa2021a7c57694b7a`。
- 安装 28.8s，复用 751 个包，下载 0 个。隔离构建共 130.58 秒，本次交付文件共 4955838 字节，候选验证 8.44 秒，切换 15.14 秒。传输未单独计时。
- 冻结安装、依赖审计、类型检查、候选浏览器水合与资源核验通过。公网比对 8 个关键 JS 和 CSS 文件。匿名会话返回 200。实测无有效中央登录时静默授权返回原页，不循环跳转，更换提示后允许新尝试。检测到可认领游客凭据时不发起静默登录。

| 服务 | 动作 | 运行镜像 |
| --- | --- | --- |
| api | 原镜像复用 | `sha256:6b4d9c7ac5ed2eb5a45d5590f7f5cc950c62d6453c60129a4c10c2cf34cfe6f0` |
| web | 更新 | `sha256:8bde080306a7a3348d25ee11d26f0adea28b78c5f073b78c3768afb5c4e5a8bb` |

## 恢复入口

生产回执位于 `/projects/yuelili.com/paste/deployment-release.json`。`/projects/yuelili.com/releases/paste/sso-deps-20261224/` 保存双端清单、运行时校验、上线复验与回收记录。`/projects/yuelili.com/backups/sso-deps-20261224/paste/` 保存切换前的配置和 `rebuild.json`。旧镜像已回收，恢复时按清单核对归档和基础镜像，重建并在隔离环境复验，只替换本次更新的服务。保留现有数据库。
