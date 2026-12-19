package testutil

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// ENV-08：测试库固定存放、按轮次与测试独立隔离、不读生产变量。
// 留痕口径（用户裁决）：轮次目录仅保留测试实际写入完成后的 .db，
// 无空占位库、无 .meta.json、无轮次 README.md。
func TestRoundIsolationAndRetention(t *testing.T) {
	t.Setenv(RoundEnvVar, "verify_round_isolation")
	t.Setenv(ProductionEnvVar, `D:\production\ignored.db`)

	root, err := RunsRoot()
	if err != nil {
		t.Fatalf("定位固定测试根目录失败: %v", err)
	}
	if !strings.HasSuffix(filepath.ToSlash(root), "/backend/testdata/runs") {
		t.Fatalf("固定根目录异常: %s", root)
	}

	p1, err := DBFile("testutil_TestRoundIsolation_A")
	if err != nil {
		t.Fatalf("分配 A 库失败: %v", err)
	}
	p2, err := DBFile("testutil_TestRoundIsolation_B")
	if err != nil {
		t.Fatalf("分配 B 库失败: %v", err)
	}
	if p1 == p2 {
		t.Fatal("不同测试必须分配独立数据库文件")
	}
	roundDir := filepath.Dir(p1)
	if filepath.Dir(p2) != roundDir {
		t.Fatalf("同轮次测试应位于同一轮次目录: %s vs %s", p1, p2)
	}
	if filepath.Dir(roundDir) != root {
		t.Fatalf("轮次目录应位于固定根目录下: %s", roundDir)
	}
	// 测试库路径不得受生产环境变量影响。
	if strings.Contains(p1, "production") {
		t.Fatalf("测试库路径不得受生产环境变量影响: %s", p1)
	}

	// 新规则：DBFile 只分配路径，未写入前不落盘、不留空占位文件。
	if _, err := os.Stat(p1); !os.IsNotExist(err) {
		t.Fatalf("分配后未写入不应有 db 文件: %s (err=%v)", p1, err)
	}

	// 真实写入后才落盘。
	db, err := sql.Open("sqlite3", p1)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE probe (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("写入测试库失败: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(p1); err != nil || fi.Size() == 0 {
		t.Fatalf("写入后 db 应落盘且非空: err=%v", err)
	}

	// 轮次目录仅含完成态 .db：无 .meta.json、无轮次 README.md。
	entries, err := os.ReadDir(roundDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".meta.json") || e.Name() == "README.md" {
			t.Errorf("轮次目录不应保留辅助文件: %s", e.Name())
		}
	}
	if _, err := os.Stat(p1 + ".meta.json"); !os.IsNotExist(err) {
		t.Errorf("不应生成 .meta.json: %v", err)
	}
	if _, err := os.Stat(filepath.Join(roundDir, "README.md")); !os.IsNotExist(err) {
		t.Errorf("不应生成轮次 README.md: %v", err)
	}
}
