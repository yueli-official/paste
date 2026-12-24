# 代码粘贴站会话升级上线记录

2026-12-24 北京时间 17:36:41 完成切换。[paste.yuelili.com](https://paste.yuelili.com)。

未登录读取个人粘贴列表按预期返回 401。公开页可用，未写入生产内容。

## 制品与验收

产品提交为 `90af91e9950933551c29810804fb76e2d7c547bb`，Workspace 固定在 `c2e98b80a3a5`，Foundation Go 固定在 `a57e15ef258a`。源码归档 SHA-256 为 `aee9c0742bb781824d7f07221fcf54035731744d214df3d79da79dc732b192b6`。

| 服务 | 生产镜像 | 镜像 ID 前 12 位 | 制品 SHA-256 前 16 位 | 组装耗时 |
| --- | --- | --- | --- | --- |
| paste-paste-api-1 | `yueli/paste:session-20261224` | `6b4d9c7ac5ed` | `28d247e295bd5cdd` | 2.59 秒 |
| paste-paste-web-1 | `yueli/paste-web:session-20261224` | `2e432faacf81` | `066f911357cf2ceb` | 2.33 秒 |

已验证基础镜像、候选和在运行的镜像 ID，复查容器健康和重启次数。各组件网络内探测两个会话接口，未知会话均返回 `active=false` 且禁止缓存。用户令牌的退出、授权撤销和会话隔离使用独立测试环境验证，没有借用生产账号。

前端依赖基线为 `273e1bcd7feeaa19fc3e4067c74e8cb89345e66599f6a0ae32f7bcbea3c48811`。冻结安装用时 25s，复用 829 个包，下载 0 个。Web 构建流程耗时 81.69s。候选与公网均使用 Playwright 复查。公网落地路径为 `/`，比对了 8 个关键 JS 和 CSS 文件的摘要。

API 构建用时 10.469 秒。传输记录为 19,832,477 字节、46.12 秒。候选启动至验收耗时 27.41 秒，切换至源站复验耗时 16.86 秒，含等待时间。

## 恢复入口

没有新增待执行的迁移，未重跑初始化或迁移。对照上一版归档中的 16 份 SQL。

- 生产回执在 `/projects/yuelili.com/paste/deployment-release.json`。
- 发布目录 `/projects/yuelili.com/releases/paste/session-20261224/` 保存来源、制品、完整摘要、候选校验、会话探测和生产复验结果。
- 恢复目录 `/projects/yuelili.com/backups/session-20261224/paste/` 保存原配置、完整读取过的数据库归档和 `rebuild.json`。

上一版运行镜像已经退役。需要恢复时，按重建索引核对旧归档、配套配置与基础镜像，在隔离环境复验后只替换对应服务。站群恢复次序见 [Identity 接入合同](../../identity/docs/consumer-integration.md)。保留当前数据库和上线后的新增数据。
