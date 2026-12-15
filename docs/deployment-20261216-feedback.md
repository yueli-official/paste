# 2026-12-16 代码分享上线记录

代码分享页和站点菜单可提交反馈，用户通过本站查看处理进度。

## 发布版本

[生产入口](https://paste.yuelili.com/) · 批次 `feedback-20261216` · 提交 `27b88a82828ce62b39d85e456b3c78d7da4e084c`

| 服务 | 操作 | 运行镜像 | 镜像 ID 前缀 | 制品 SHA-256 前缀 |
| --- | --- | --- | --- | --- |
| paste-web | 更新 | `yueli/paste-web:feedback-20261216` | `455ad0a95c52` | `fce6acf9bbeaaba6` |
| paste-api | 更新 | `yueli/paste:feedback-20261216` | `95df8e822bd8` | `63265099a2500a7c` |

项目 `paste` 使用 `/projects/yuelili.com/paste/compose.yaml`。配套源码、完整制品摘要、运行身份和前一版记录保存在 `/projects/yuelili.com/paste/deployment-release.json`。发布包位于 `/projects/yuelili.com/releases/paste/feedback-20261216/`。

## 核验

已在浏览器核对账号署名、匿名提交、类型切换和历史查询入口。通过 HTTPS 核对页面及关键 JS、CSS 摘要，确认反馈配置来自本站，拒绝跨站请求和未登录的账号访问。提交、回查、回复与补充使用隔离库。生产未提交测试来信。未执行数据库迁移。

之前的 API 未找到可验证的重建包。保留镜像 `yueli/paste:runtime-compact-20261129-48a3f36f68b3` 用于恢复。迁移服务沿用原有镜像，未执行迁移。

冻结依赖安装 44.49 秒，复用 829 个包，下载 0 个。Web 构建 37.05 秒。Linux 构建耗时为 paste-healthcheck 4.07 秒、paste-migrate 4.82 秒、paste 17.43 秒。上传 18,391,040 字节，用时 44.09 秒。候选检查 3.4 秒。paste-web 切换 2.04 秒、paste-api 切换 3.59 秒。

## 恢复

已保存并校验配置与数据库备份，另在隔离实例完成还原演练。恢复材料在 `/projects/yuelili.com/backups/feedback-20261216/paste/`。按回执核对原版本，从原发布包重建 Web 镜像，API 使用保留的原镜像并恢复 `config.tgz` 中对应的配置。仅切换受影响的 `paste-web`、`paste-api`，再核对健康和公网入口。保留已有查询码的回访入口和现有业务数据。不自动回退数据库。
