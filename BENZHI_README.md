# BENZHI 评测说明：学术引文更正传播影响证明服务

## 服务概况

- 模块名：`task176-citeprop`，Go 1.26.3，SQLite 持久化（`modernc.org/sqlite`）。
- 用途：研究诚信编辑登记文献版本、断言与引用关系；发布更正后沿引用图传播影响，生成可审计的影响通告快照。

## 标准命令

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
go run ./cmd/citeprop --smoke-test
```

## --smoke-test 契约

`--smoke-test` **不启动长驻服务**，一次性完成：

1. 登记两篇文献并登记版本；
2. 登记断言并建立引用边（直接支持 / 背景）；
3. 发布更正 → 触发影响传播，断言 2 条影响（结论级 + 提示级）；
4. 发布通告（冻结快照）；
5. **关闭并重开数据库**：验证更正、通告、影响均恢复，已发布通告快照未被改写；
6. 追加新引用（方法依赖），确认只进入下一版影响分析；
7. 编辑裁决：确认一条影响、为另一条提出争议，验证争议保留；
8. 创建订阅并生成摘要。

以退出码 0 结束即通过；任何一步失败以非 0 退出并打印 `selfcheck FAILED: <原因>`。

## HTTP API（前缀 /api）

- `POST /api/versions`：创建文献版本（逻辑标识须 `<学科>-<编号>`，学科白名单 CHEM/BIO/PHYS/MATH/MED/CS/PSY/STAT）。
- `POST /api/versions/{id}/register`：登记版本（草稿 → 已登记）。
- `POST /api/assertions`：登记断言（仅已登记版本的断言可被引用）。
- `POST /api/citations`：登记引用边（relation ∈ direct_support|method_dependency|background|miscited）。
- `POST /api/corrections`：发布更正 → 返回更正、传播运行摘要与待确认通告。
- `POST /api/notices/{id}/publish`：发布通告（冻结）。
- `GET /api/impacts/{id}/path`：影响路径证据（含可裁剪证明）。
- `POST /api/impacts/{id}/verdict`：编辑裁决（confirm|miscite|contest）。
- `POST /api/subscriptions` / `POST /api/digests`：订阅与摘要。
- `GET /api/stats` / `GET /api/health`：统计与健康检查。

## Docker 双架构

```bash
bash build_benzhi_docker.sh citeprop linux/amd64
bash build_benzhi_docker.sh citeprop linux/arm64
docker run --rm citeprop:latest --smoke-test   # 只传 flag，不追加路径参数
```
