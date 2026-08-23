# 学术引文更正传播影响证明服务（task176-citeprop）

研究诚信编辑在发现引文更正、撤稿或数据替换后，需要确定哪些论文中的具体断言需要复核，并向作者提供可审计的传播路径。本服务登记文献版本、断言与引用关系，发布更正后沿引用图计算影响并生成冻结的影响通告。

## 业务闭环

1. 登记文献版本（草稿 → 已登记），在版本下登记断言；
2. 断言间建立引用边，分类为 **直接支持 / 方法依赖 / 仅背景引用 / 误连**；
3. 对已登记版本发布更正，系统从被更正断言出发沿引用图反向传播影响：
   - 直接支持 → 结论待复核（pending_review）
   - 方法依赖 → 复现实验待确认（confirm_reproduction）
   - 背景引用 → 仅提示（notice）
4. 编辑确认每条影响或标记误连，随后发布影响通告（快照冻结）；
5. 新引文进入下一版影响分析，**不会改写旧通告**。

## 标准命令

```bash
# 构建
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...

# 静态检查
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...

# 单元测试
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...

# 离线自检（完整业务闭环 + 重启恢复验证，退出码 0 为通过）
CGO_ENABLED=0 GOTOOLCHAIN=local go run ./cmd/citeprop --smoke-test

# 启动服务
CGO_ENABLED=0 GOTOOLCHAIN=local go run ./cmd/citeprop --addr :8080 --db citeprop.db
```

## API 入口（前缀 /api）

| 能力 | API |
| --- | --- |
| 文献版本 | `POST/GET /api/versions`、`GET /api/versions/{id}`、`POST /api/versions/{id}/register\|correct\|withdraw` |
| 断言 | `POST/GET /api/assertions`、`GET /api/assertions/{id}`、`POST /api/assertions/{id}/challenge\|confirm\|revoke` |
| 引用边 | `POST/GET /api/citations`、`GET /api/citations/{id}`、`PUT /api/citations/{id}`、`POST /api/citations/{id}/miscite` |
| 更正与传播 | `POST /api/corrections`、`GET /api/corrections(/{id})`、`GET /api/runs/{id}(/impacts)`、`GET /api/impacts/{id}/path` |
| 裁决与争议 | `POST /api/impacts/{id}/verdict`、`GET /api/disputes` |
| 通告与摘要 | `POST /api/notices/{id}/publish`、`GET /api/notices(/{id})`、`POST /api/subscriptions`、`POST/GET /api/digests` |
| 系统 | `GET /api/stats`、`GET /api/health` |

## 数据持久化

SQLite（纯 Go 驱动 `modernc.org/sqlite`，CGO 无关）。`--smoke-test` 关闭重开同一数据库验证持久化与重启恢复；未完成的传播运行以游标记录，重启后继续。

## Docker

```bash
# 双架构构建 + 冒烟
bash build_benzhi_docker.sh citeprop linux/amd64
bash build_benzhi_docker.sh citeprop linux/arm64
docker run --rm citeprop:latest --smoke-test
```
