# [Povgame Git](https://github.com/povgame/povgame-git)
基于 Go + Gin 开发的 povgame 代码平台网关（:8082），封装 Gitea REST、翻译权限、调度流水线。

- 起：`go mod tidy && go run .`
- 依赖 Gitea（只监听 `127.0.0.1:3000`，M2 才加入）
- 不自研 Git 存储，只做「翻译层」

骨架只到「能启动」。

## 许可证

本项目采用 [Business Source License 1.1（BSL 1.1）](LICENSE)，具体条款请参阅 [LICENSE 文件](LICENSE)。
