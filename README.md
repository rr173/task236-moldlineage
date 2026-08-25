# 古钱币铸造模具谱系推断服务 (task236-moldlineage)

面向钱币学研究者的纯后端服务：从大量钱币观察中，利用铸造痕迹（边缘缺陷、砂眼等）
的空间变换对齐，推断钱币之间是否共享同一铸造模具，并维护可否决的模具传递谱系。

## 业务闭环

1. **导入观察**：录入钱币轮廓、重量与直径测量（含误差），生成幂等指纹。
2. **校验特征**：标注局部铸造痕迹，校验为有效 / 磨损 / 排除（腐蚀伪迹）。
3. **误差感知对齐**：对两枚钱币的同类特征配对，估计 2D 相似变换并评估稳定性。
4. **共享模具推断**：稳定对应累积为同模证据，不稳定对应累积为互斥证据，形成候选关系。
5. **谱系发布**：确认/否决关系，发布不可变谱系快照（发布即替代前一版本）。

## 状态机

- 观察批次：`recording → pending → published → sealed`（封存冻结证据权重）
- 钱币特征：`checking → valid | worn | excluded`
- 模具关系：`candidate → confirmed | rejected`；`candidate → mutual`（互斥）
- 谱系快照：`draft → published → superseded`（替代）

## 构建与运行

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./cmd/moldlineage
./moldlineage --addr :8080 --db moldlineage.db
./moldlineage --smoke-test        # 端到端自检 + 重启恢复验证
```

## API 入口（前缀 /api）

| 能力 | API 入口 | 生产实现 |
| --- | --- | --- |
| 健康检查 | `GET /api/health` | httpapi → service |
| 批次列表/创建 | `GET/POST /api/batches` | observation → store.BatchStore |
| 批次详情/推进/封存 | `GET /api/batches/{id}`、`POST /api/batches/{id}/advance`、`POST /api/batches/{id}/seal` | observation |
| 观察导入/详情 | `POST /api/observations`、`GET /api/observations/{id}` | observation → store.ObservationStore |
| 特征添加/校验 | `POST /api/features`、`POST /api/features/{id}/validate\|worn\|exclude` | feature → store.FeatureStore |
| 模具关系推断 | `POST /api/infer` | service.MatchingService → store.MatchStore/RelationStore |
| 稳定匹配查询 | `GET /api/matches?obs_a=&obs_b=` | store.MatchStore |
| 关系列表/裁决 | `GET /api/relations?batch_id=`、`POST /api/relations/{batch}/{a}/{b}/confirm\|reject\|mutual` | lineage |
| 快照列表/创建/发布 | `GET/POST /api/snapshots`、`POST /api/snapshots/{id}/publish\|supersede` | lineage → store.SnapshotStore |
| 自检/统计 | `GET /api/selfcheck`、`GET /api/stats` | service/stores |

## 持久化

SQLite（`modernc.org/sqlite`，CGO 无关）单文件库，保存特征坐标、误差范围、
匹配变换、候选关系与谱系快照；`--smoke-test` 关闭重开同一数据库验证恢复。

## 组件版本

Go 1.26.3，SQLite 3.46.1（见 `component-versions.json`）。
