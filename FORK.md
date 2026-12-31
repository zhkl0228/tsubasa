# Tsubasa 节点版

这个 fork 基于 [AFK-in-RL/tsubasa v314.03](https://github.com/AFK-in-RL/tsubasa/tree/v314.03)，保留上游 Go 模块路径、协议和控制接口。PAC 的节点安装脚本和定时更新任务都从 [zhkl0228/tsubasa 的正式 Release](https://github.com/zhkl0228/tsubasa/releases) 下载程序。

## 内置站点

`tsubasa-tun` 在 `-mode server -look-site 127.0.0.1:18443` 时启用内置站点。该地址留给节点部署使用。使用其他回环目标时仍按上游方式转发。站点从工作目录的 `config.json` 读取域名，例如 `{"server":"ts.example.org","port":443}`。域名须直连本机。

- TCP 80 处理 ACME 验证和 HTTPS 跳转。TCP 443 提供 HTTPS。证书由 autocert 自动申请、续期，缓存在工作目录的 `acme/`。
- UDP 443 由 Tsubasa 监听。HTTP/3 请求转给进程内的回环 UDP 18443。HTTPS 和 HTTP/3 都返回默认 404 页面，无需 Caddy。
- 部署时保留工作目录。升级只需更换程序和随附的许可文件。

## 构建和发布

使用 go.mod 指定的 Go 版本。版本号前两段沿用上游，最后一段是该上游版本的 fork 修订号。例如基于 `v314.03` 的第一版使用 `fork-v314.03.1`。

```sh
bash tools/release/fork.sh fork-v314.03.1
(cd dist/fork && shasum -a 256 -c hashes.txt)
```

构建脚本运行 HTTPS 和 HTTP/3 回环测试，并在 `dist/fork/` 生成 `tsubasa-tun-linux-amd64.tar.gz`、`tsubasa-tun-linux-arm64.tar.gz` 和 `hashes.txt`。每个包只包含 `tsubasa-tun`、`LICENSE` 和 `NOTICE`。该示例中程序的 `-version` 输出包含 `314.03.1-fork`。

[发版工作流](.github/workflows/fork-release.yml) 收到 `fork-v*` 标签时创建正式 Release 并标为 latest。手动运行工作流只产出预览包。节点按三个数字比较版本，校验 GitHub 附件摘要和程序自报版本后才替换。发布前需确认 Java 客户端与新版本兼容。

上游采用 [PolyForm Noncommercial](LICENSE)，保留 [NOTICE](NOTICE)。
