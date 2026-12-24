# paste.yuelili.com 共享前端更新

2026-12-25 北京时间 00:45:38 切换 [Web 服务](https://paste.yuelili.com/)。本次沿用后端运行镜像及数据库，无迁移。

## 发布证据

- 产品提交 `8148d0ca550b814bd3969518bde81e2794a64a04`，Foundation `a1df10bc8459b67750fae3ff66c1af5c991ad0b9`。Workspace 以 `77bf1cee9b8c` 为基础，发布时的固定版本保存在制品目录的 `repos.lock.yaml`，SHA-256 为 `3b9a60a3ea225518b7ec711f3768f52791b8d834b75844b45bdc1be995625b4e`。
- 源码归档 SHA-256 为 `4021ca4d8df656d0f5438f5367bccb3abcd14320280fb0b3c9468d3e864729ee`，Web 归档为 `eb20ad779054b035e7b95b13e11b8f04687d342537f83010090ba27fa44b0b38`，复用 API 制品为 `28d247e295bd5cdd1a4a3312f98a4d37237d50232197f5daa2021a7c57694b7a`。
- 冻结安装 40.8 秒，复用 751 个包，下载 0 个包。隔离构建总计 146.75 秒。传输 4484833 字节用时 22.31 秒，远端已有 0 个相同文件。组装镜像 2.96 秒，候选校验 3.74 秒，切换 10.33 秒。
- 候选浏览器核验 28 个加载的脚本和样式。公网浏览器加载正常，服务端核对 8 个关键资源摘要。匿名会话接口返回 HTTP 200。未使用真实用户身份或执行交易。

| 服务 | 动作 | 运行镜像 |
| --- | --- | --- |
| api | 复用 | `sha256:6b4d9c7ac5ed2eb5a45d5590f7f5cc950c62d6453c60129a4c10c2cf34cfe6f0` |
| web | 切换 | `sha256:49eb8a92ccce466760c3c926aa0312161d7731c59c95b01694995b5e564302e1` |

## 恢复

线上回执为 `/projects/yuelili.com/paste/deployment-release.json`。本次制品和验证证据保存在 `/projects/yuelili.com/releases/paste/foundation-20261225/`，配置备份与 `rebuild.json` 位于 `/projects/yuelili.com/backups/foundation-20261225/paste/`。已核实旧 Web 镜像不再被引用并回收。如需恢复，核对上一版 `sso-deps-20261224` 的 Web 制品、运行时和配置摘要，重建并在隔离环境验证，按原 Compose 入口仅切换 Web。
