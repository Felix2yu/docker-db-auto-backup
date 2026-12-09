package main

import (
	"strings"
	"testing"
)

func TestFormatTree(t *testing.T) {
	results := []backupResult{
		{
			name:         "psql",
			providerType: "postgres",
			dbs: []databaseInfo{
				{name: "appdb", isSystem: false},
				{name: "postgres", isSystem: true},
			},
		},
		{name: "cache", providerType: "redis"},
		{name: "sql", providerType: "mysql"},
	}
	got := formatTree(results)
	want := "### PostgreSQL\n- psql\n  - appdb\n  - *postgres*\n\n### MySQL\n- sql\n\n### Redis\n- cache"
	if got != want {
		t.Errorf("formatTree:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// 警告要出现在标题之后的顶部，不能被几十行容器/数据库清单压到通知末尾。
func TestFormatReportWarningsFirst(t *testing.T) {
	m := &backupManifest{
		Date:   "2026-12-09",
		Status: statusPartial,
		Warnings: []string{
			"容器 old-pg 上次有备份、本次缺失",
			"容器 pg 备份体积较上次下降 60%",
		},
		Containers: []containerManifest{{
			Name: "pg", Provider: "postgres",
			Files: []fileEntry{{Path: "pg.sql", Database: "appdb", Size: 42}},
		}},
		Failures: []string{"rd: 导出失败"},
	}
	body := formatReport(m, "3 秒")
	title := strings.Index(body, "**备份部分失败**")
	warning := strings.Index(body, "**警告：**")
	tree := strings.Index(body, "**已备份容器：**")
	failures := strings.Index(body, "**失败明细：**")
	if title < 0 || warning < 0 || tree < 0 || failures < 0 {
		t.Fatalf("通知正文缺少预期段落:\n%s", body)
	}
	if !(title < warning && warning < tree && warning < failures) {
		t.Errorf("警告应紧跟标题、排在其他段落之前:\n%s", body)
	}
	if !strings.Contains(body[warning:tree], "old-pg") || !strings.Contains(body[warning:tree], "下降 60%") {
		t.Errorf("两条警告都应出现在顶部:\n%s", body)
	}
}

func TestFormatTreeEmpty(t *testing.T) {
	if got := formatTree(nil); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

// 未知 provider 也要出现在树上，不能因为不在内置分组里就被丢掉。
func TestFormatManifestTreeGroupsUnknownProviders(t *testing.T) {
	m := &backupManifest{Containers: []containerManifest{
		{Name: "pg", Provider: "postgres", Mode: modeSingle, Files: []fileEntry{{Path: "a", Size: 10}}},
		{Name: "misc", Files: []fileEntry{{Path: "b", Size: 5, Database: "b"}}},
		{Name: "custom", Provider: "mydb", Mode: "unknown-mode", Files: []fileEntry{{Path: "c.sql"}}},
	}}
	out := formatManifestTree(m)
	for _, want := range []string{"### PostgreSQL", "### 其他", "custom", "b (5 B)"} {
		if !strings.Contains(out, want) {
			t.Errorf("树里应包含 %q:\n%s", want, out)
		}
	}
	if formatManifestTree(nil) != "" || formatManifestTree(&backupManifest{}) != "" {
		t.Error("空清单应返回空树")
	}
	if formatReport(nil, "1 秒") != "" {
		t.Error("空清单不应生成报告")
	}
}
