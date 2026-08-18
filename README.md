# tsvault

本机时序仓：写入采样点、按步长降采样、窗口滚动聚合、过期清理，重启后重放预写日志恢复最后一次成功提交。持久化落在本机目录的 SQLite 与 WAL 文件。时钟默认北京时间（Asia/Shanghai）。

`docker compose up --build -d --wait` 后访问 http://127.0.0.1:18103/ 。

## HTTP 接口

- `GET  /health` — 健康探针，返回 200。
- `GET  /` — 运维页（embed.FS 内嵌）。
- `POST /v1/write` — 写入采样点，body：`{"series":"cpu","points":[{"ts":1700000000,"value":1.5}]}`。
- `GET  /v1/series` — 序列列表；`POST /v1/series` — 注册序列。
- `GET  /v1/series/{name}` — 序列详情。
- `GET  /v1/series/{name}/query?start=&end=&step=&reducer=` — 按步长降采样，reducer 为 last/first/sum/count/min/max/avg。
- `POST /v1/rollup?series=&window=` — 把窗口内点压成聚合块。
- `GET  /v1/recent?n=` / `GET  /v1/errors?n=` — 最近写入 / 最近错误视图。

## 本地构建与测试

```bash
go build ./...
go test ./...
go vet ./...
```
