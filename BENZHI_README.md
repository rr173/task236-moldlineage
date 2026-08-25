基于 Go 实现的古钱币铸造模具谱系推断 Web 项目，一款后端服务，完成局部铸造缺陷的误差感知对齐、共享模具候选推断与可追溯谱系快照发布。

# BENZHI 评测说明

## 项目类型
古钱币铸造模具谱系推断服务。钱币学研究者导入钱币观察与局部铸造痕迹，
通过误差感知的 2D 相似变换对齐评估稳定性，推断同模铸造关系，并发布可追溯的谱系快照。

## 命令
```bash
# 构建
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...

# 静态检查与测试
CGO_ENABLED=0 GOTOOLCHAIN=local go test ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet ./...

# 启动长驻服务
./moldlineage --addr :8080 --db moldlineage.db

# 端到端自检（不启动服务，验证持久化与重启恢复）
./moldlineage --smoke-test
```

## API
所有路由前缀 `/api`，详见 README.md 的 API 入口表。核心：
- `POST /api/batches` 创建批次
- `POST /api/observations` 导入钱币观察（幂等指纹）
- `POST /api/features` 添加局部痕迹特征
- `POST /api/features/{id}/validate|worn|exclude` 特征校验
- `POST /api/infer` 推断一对钱币的共享模具关系
- `POST /api/relations/{batch}/{a}/{b}/confirm|reject|mutual` 关系裁决
- `POST /api/snapshots` + `POST /api/snapshots/{id}/publish` 谱系快照发布

## Docker 双架构
`benzhi.Dockerfile` 使用 Go 1.26.3 module mode 构建，入口为 `/app/moldlineage`，默认执行 `--smoke-test`。
`build_benzhi_docker.sh [镜像名] [平台]` 使用指定平台构建镜像；默认平台为 `linux/amd64`。
双架构基线证明由验收工具在项目私有目录维护，不依赖仓库内脚本。

## --smoke-test 契约
不启动长驻服务；真实创建批次→导入两枚共享边缘缺陷的钱币→添加并校验特征→
推断并确认关系→发布谱系快照→关闭并重开数据库验证重建→校验幂等拒绝，最后 exit 0。
