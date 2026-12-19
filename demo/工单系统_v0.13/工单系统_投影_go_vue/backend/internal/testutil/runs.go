// Package testutil 管理测试数据库文件。
// 规格 ENV-08：测试不读取生产环境变量 SPECX_DEMO_DB_PATH；
// 测试库固定存放在 backend/testdata/runs/round_NNN/ 下，按轮次与测试独立隔离，保留可查。
// 留痕口径（用户裁决）：轮次目录仅保留测试实际写入完成后的 .db 文件；
// 不创建空占位库，不写 .meta.json，不写轮次 README.md。
package testutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ProductionEnvVar 生产专用环境变量名，测试代码不得读取它。
const ProductionEnvVar = "SPECX_DEMO_DB_PATH"

// RoundEnvVar 可选：显式指定测试轮次名，便于人工按轮次归档与查阅。
const RoundEnvVar = "SPECX_TEST_ROUND"

// BackendRoot 由源码位置定位 backend 根目录，避免受 go test 工作目录影响。
func BackendRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("无法定位 testutil 源码路径")
	}
	// file = <backend>/internal/testutil/runs.go
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..")), nil
}

// RunsRoot 固定的测试轮次根目录：<backend>/testdata/runs。
func RunsRoot() (string, error) {
	root, err := BackendRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "testdata", "runs"), nil
}

// roundWindow 同一时间窗内的多次 go test（含多包并行进程）归属同一轮次；
// 超过时间窗自动开启下一轮，历史轮次永久保留。
const roundWindow = 10 * time.Minute

type roundState struct {
	Round     string    `json:"round"`
	StartedAt time.Time `json:"started_at"`
}

// CurrentRound 返回本进程所属轮次目录：优先 SPECX_TEST_ROUND，
// 否则按时间窗复用/原子开启 round_NNN，保证单次 go test 多包同轮、跨轮互不覆盖。
func CurrentRound() (string, error) {
	root, err := RunsRoot()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	if explicit := sanitize(os.Getenv(RoundEnvVar)); explicit != "" {
		dir := filepath.Join(root, explicit)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		return dir, nil
	}

	statePath := filepath.Join(root, "current_round.json")
	for attempt := 0; attempt < 8; attempt++ {
		if data, err := os.ReadFile(statePath); err == nil {
			var st roundState
			if json.Unmarshal(data, &st) == nil && time.Since(st.StartedAt) < roundWindow {
				dir := filepath.Join(root, st.Round)
				if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
					return dir, nil
				}
			}
			_ = os.Remove(statePath)
		}
		f, err := os.OpenFile(statePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			continue
		}
		name, err := nextRoundName(root)
		if err != nil {
			f.Close()
			return "", err
		}
		dir := filepath.Join(root, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			f.Close()
			return "", err
		}
		_ = json.NewEncoder(f).Encode(roundState{Round: name, StartedAt: time.Now()})
		_ = f.Close()
		return dir, nil
	}
	return "", fmt.Errorf("无法分配新的测试轮次目录")
}

func nextRoundName(root string) (string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	max := 0
	for _, e := range entries {
		var n int
		if _, err := fmt.Sscanf(e.Name(), "round_%d", &n); err == nil && n > max {
			max = n
		}
	}
	return fmt.Sprintf("round_%03d", max+1), nil
}

// DBFile 为本轮次内的单个测试分配独立的 .db 文件路径。
// 这里只分配路径，不创建文件：文件由测试中的 SQLite.Open 实际写入后才落盘。
// 因此轮次目录里只有"测试完成后的 db"——没有真实写入的测试不会留下任何文件。
// 同名测试在同轮次重复执行（如 go test -count=2）按序号递增，不覆盖已完成的文件。
func DBFile(name string) (string, error) {
	roundDir, err := CurrentRound()
	if err != nil {
		return "", err
	}
	base := sanitize(name)
	if base == "" {
		base = "unnamed"
	}
	for seq := 1; seq < 1000; seq++ {
		fileName := base
		if seq > 1 {
			fileName = fmt.Sprintf("%s_%02d", base, seq)
		}
		dbPath := filepath.Join(roundDir, fileName+".db")
		// 已存在的库文件属于此前完成的测试，换下一个序号，避免覆盖。
		if _, err := os.Stat(dbPath); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return "", err
		}
		return dbPath, nil
	}
	return "", fmt.Errorf("无法为测试 %s 分配独立数据库文件", name)
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return strings.Trim(b.String(), "._")
}
