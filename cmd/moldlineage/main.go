// Command moldlineage 是古钱币铸造模具谱系推断服务的入口。
//
// 支持：
//
//	--addr :端口      启动长驻 HTTP 服务（默认 :8080）
//	--db   路径       SQLite 数据库路径（默认 ./moldlineage.db）
//	--smoke-test      不启动服务，执行端到端自检并验证重启恢复后退出
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"task236-moldlineage/internal/httpapi"
	"task236-moldlineage/internal/service"
	"task236-moldlineage/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP 监听地址")
	dbPath := flag.String("db", "moldlineage.db", "SQLite 数据库路径")
	smoke := flag.Bool("smoke-test", false, "执行端到端自检并验证重启恢复后退出")
	flag.Parse()

	if *smoke {
		if err := runSmoke(*dbPath); err != nil {
			log.Fatalf("smoke-test failed: %v", err)
		}
		fmt.Println("smoke-test: OK (persistence + restart recovery verified)")
		return
	}

	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	stores := store.NewStores(db)
	eng := service.BuildEngine(stores.Batches, stores.Obs, stores.Features, stores.Match, stores.Relations, stores.Snapshots)

	mux := http.NewServeMux()
	srv := httpapi.NewServer(eng, stores)
	srv.Register(mux)

	log.Printf("moldlineage listening on %s (db=%s)", *addr, *dbPath)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatalf("server: %v", err)
	}
}

// runSmoke 真实执行业务闭环并验证持久化与重启恢复。
func runSmoke(path string) error {
	// 使用临时库，避免污染运行环境。
	tmp := path + ".smoke"
	_ = os.Remove(tmp)

	db, err := store.Open(tmp)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	stores := store.NewStores(db)
	eng := service.BuildEngine(stores.Batches, stores.Obs, stores.Features, stores.Match, stores.Relations, stores.Snapshots)

	// 1) 创建批次（录入中）。
	b, err := eng.Obs.CreateBatch("smoke-batch", "self-test")
	if err != nil {
		return fmt.Errorf("create batch: %w", err)
	}
	// 2) 导入两枚共享边缘缺陷的钱币观察。
	o1, err := eng.Obs.ImportObservation(b.ID, "开元通宝", 3.96, 0.02, 24.5, 0.1)
	if err != nil {
		return fmt.Errorf("import o1: %w", err)
	}
	o2, err := eng.Obs.ImportObservation(b.ID, "开元通宝", 3.95, 0.03, 24.4, 0.1)
	if err != nil {
		return fmt.Errorf("import o2: %w", err)
	}
	// 3) 为两枚观察添加同类局部痕迹特征（坐标相近，模拟同模复制）。
	if _, err := eng.Feature.Add(o1.ID, "edge_crack", 10.0, 5.0, 0.1, 1.0); err != nil {
		return fmt.Errorf("feat o1: %w", err)
	}
	if _, err := eng.Feature.Add(o2.ID, "edge_crack", 10.2, 5.1, 0.12, 1.0); err != nil {
		return fmt.Errorf("feat o2: %w", err)
	}
	if err := eng.Feature.Validate(1); err != nil {
		return fmt.Errorf("validate f1: %w", err)
	}
	if err := eng.Feature.Validate(2); err != nil {
		return fmt.Errorf("validate f2: %w", err)
	}
	if err := eng.Obs.Advance(b.ID); err != nil {
		return fmt.Errorf("advance to pending: %w", err)
	}
	if err := eng.Obs.Advance(b.ID); err != nil {
		return fmt.Errorf("advance to published: %w", err)
	}
	// 4) 推断两枚钱币的模具关系。
	rel, err := eng.Matching.InferPair(b.ID, o1.ID, o2.ID)
	if err != nil {
		return fmt.Errorf("infer: %w", err)
	}
	if rel.EvidenceCount <= 0 {
		return fmt.Errorf("expected positive evidence, got %d", rel.EvidenceCount)
	}
	// 5) 确认关系并发布谱系快照。
	if err := eng.Lineage.Confirm(b.ID, o1.ID, o2.ID); err != nil {
		return fmt.Errorf("confirm: %w", err)
	}
	snap, err := eng.Lineage.CreateSnapshot(b.ID, "smoke-snap", nil, 1)
	if err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	if err := eng.Lineage.PublishSnapshot(snap.ID); err != nil {
		return fmt.Errorf("publish snap: %w", err)
	}

	// 6) 关闭数据库，重新打开验证重启恢复。
	relID1 := rel.ID
	_ = db.Close()

	db2, err := store.Open(tmp)
	if err != nil {
		return fmt.Errorf("reopen: %w", err)
	}
	defer db2.Close()
	stores2 := store.NewStores(db2)
	eng2 := service.BuildEngine(stores2.Batches, stores2.Obs, stores2.Features, stores2.Match, stores2.Relations, stores2.Snapshots)

	recovered, err := eng2.Lineage.GetRelation(b.ID, o1.ID, o2.ID)
	if err != nil {
		return fmt.Errorf("recover relation: %w", err)
	}
	if recovered.ID != relID1 || recovered.Status != "confirmed" {
		return fmt.Errorf("restart recovery mismatch: got %+v", recovered)
	}
	recSnap, err := stores2.Snapshots.Get(snap.ID)
	if err != nil {
		return fmt.Errorf("recover snapshot: %w", err)
	}
	if recSnap.Status != "published" {
		return fmt.Errorf("snapshot not persisted as published: %s", recSnap.Status)
	}

	// 7) 幂等指纹校验：重复导入应被拒绝。
	if _, err := eng2.Obs.ImportObservation(b.ID, "开元通宝", 3.96, 0.02, 24.5, 0.1); err == nil {
		return fmt.Errorf("expected duplicate rejection, got nil")
	}

	_ = os.Remove(tmp)
	return nil
}
