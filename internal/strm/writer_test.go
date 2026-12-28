package strm

import (
	"os"
	"path/filepath"
	"testing"

	"litepan/internal/domain"
)

func TestLocalRelPathKeepsExistingNamingWhenISOCompatibilityDisabled(t *testing.T) {
	got := LocalRelPath("影音库", []string{"电影"}, "电影.iso", false)
	want := "影音库/电影/电影.strm"
	if got != want {
		t.Fatalf("LocalRelPath() = %q, want %q", got, want)
	}
}

func TestNormalizeGroupDir(t *testing.T) {
	cases := map[string]string{
		"":          "",
		"电影":        "电影",
		"/电影":       "电影",
		"电影/":       "电影",
		"/电影/港台":    "电影/港台",
		"电影//港台":    "电影/港台",
		"电影/../港台":  "电影/港台",
		"电影\\港台":    "电影/港台",
		" 电影 / 港台 ": "电影/港台",
	}
	for in, want := range cases {
		if got := NormalizeGroupDir(in); got != want {
			t.Errorf("NormalizeGroupDir(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTaskRelDirAndLocalRelPathWithGroup(t *testing.T) {
	if got := TaskRelDir("电影/港台", "电影1"); got != "电影/港台/电影1" {
		t.Fatalf("TaskRelDir = %q", got)
	}
	if got := TaskRelDir("", "电影1"); got != "电影1" {
		t.Fatalf("TaskRelDir 空分组 = %q", got)
	}
	rel := LocalRelPath("电影/港台/电影1", []string{"Season 1"}, "1.mp4", false)
	if rel != filepath.Join("电影", "港台", "电影1", "Season 1", "1.strm") {
		t.Fatalf("LocalRelPath 多级 = %q", rel)
	}
}

func TestMetadataRelPathAndLocalTaskDirKeepGroupSegments(t *testing.T) {
	if got := metadataRelPath("电影/光鸭测试", []string{"Season 1"}, "poster.jpg"); got != filepath.Join("电影", "光鸭测试", "Season 1", "poster.jpg") {
		t.Fatalf("metadataRelPath 多级 = %q", got)
	}
	if got := localTaskDir("/tmp/root", "电影/光鸭测试", []string{"Season 1"}); got != filepath.Join("/tmp/root", "电影", "光鸭测试", "Season 1") {
		t.Fatalf("localTaskDir 多级 = %q", got)
	}
	if got := TaskOutputDir("/tmp/root", "电影/光鸭测试"); got != filepath.Join("/tmp/root", "电影", "光鸭测试") {
		t.Fatalf("TaskOutputDir 多级 = %q", got)
	}
}

func TestLocalRelPathUsesISOSuffixWhenCompatibilityEnabled(t *testing.T) {
	got := LocalRelPath("影音库", []string{"电影"}, "电影.iso", true)
	want := "影音库/电影/电影.iso.strm"
	if got != want {
		t.Fatalf("LocalRelPath() = %q, want %q", got, want)
	}
}

func TestAlignMetadataItemsForISO(t *testing.T) {
	items := []metadataItem{
		newMetadataItem("nfo", "电影.nfo", "影音库", []string{"电影"}),
		newMetadataItem("sub", "电影.zh-CN.srt", "影音库", []string{"电影"}),
		newMetadataItem("poster", "电影-poster.jpg", "影音库", []string{"电影"}),
		newMetadataItem("thumb", "电影-thumb.jpg", "影音库", []string{"电影"}),
		newMetadataItem("folder-poster", "poster.jpg", "影音库", []string{"电影"}),
		newMetadataItem("other", "电影2.nfo", "影音库", []string{"电影"}),
		newMetadataItem("direct", "电影.iso.nfo", "影音库", []string{"电影"}),
		newMetadataItem("direct-poster", "电影.iso-poster.jpg", "影音库", []string{"电影"}),
	}
	media := []mediaCandidate{{fileID: "iso", fileName: "电影.iso", relDirs: []string{"电影"}}}

	got := alignMetadataItems("影音库", media, items, true, nil)
	want := []string{
		"影音库/电影/电影.iso.nfo",
		"影音库/电影/电影.iso.zh-CN.srt",
		"影音库/电影/电影.iso-poster.jpg",
		"影音库/电影/电影.iso-thumb.jpg",
		"影音库/电影/poster.jpg",
		"影音库/电影/电影2.nfo",
		"影音库/电影/电影.iso.nfo",
		"影音库/电影/电影.iso-poster.jpg",
	}
	for i, item := range got {
		if item.relPath != want[i] {
			t.Fatalf("item %d relPath = %q, want %q", i, item.relPath, want[i])
		}
	}
	if got[0].legacyRelPath != "影音库/电影/电影.nfo" {
		t.Fatalf("legacyRelPath = %q, want original metadata path", got[0].legacyRelPath)
	}
	if got[6].legacyRelPath != "" || got[7].legacyRelPath != "" {
		t.Fatalf("direct ISO metadata should not be rewritten")
	}
}

func TestAlignMetadataItemsKeepsCompleteDottedISOStem(t *testing.T) {
	items := []metadataItem{
		newMetadataItem("nfo", "电影.2024.nfo", "影音库", []string{"电影"}),
		newMetadataItem("other", "电影.2025.nfo", "影音库", []string{"电影"}),
	}
	media := []mediaCandidate{{fileID: "iso", fileName: "电影.2024.iso", relDirs: []string{"电影"}}}

	got := alignMetadataItems("影音库", media, items, true, nil)
	if got[0].relPath != "影音库/电影/电影.2024.iso.nfo" {
		t.Fatalf("dotted ISO metadata = %q", got[0].relPath)
	}
	if got[1].relPath != "影音库/电影/电影.2025.nfo" {
		t.Fatalf("different metadata = %q", got[1].relPath)
	}
}

func TestAlignISOMetadataInSubdirectory(t *testing.T) {
	media := []mediaCandidate{{fileName: "剧集.S01E01.ISO", relDirs: []string{"Season 01"}}}
	items := []metadataItem{
		newMetadataItem("sub", "剧集.S01E01.ass", "任务", []string{"Season 01", "Subs"}),
		newMetadataItem("other", "剧集.S01E02.ass", "任务", []string{"Season 01", "Subs"}),
		newMetadataItem("deep", "剧集.S01E01.ass", "任务", []string{"Season 01", "Subs", "Subs"}),
	}
	for _, enabled := range []bool{false, true} {
		got := alignMetadataItems("任务", media, items, enabled, parseMetadataSubdirectories("Subs"))
		want := items[0].relPath
		if enabled {
			want = "任务/Season 01/Subs/剧集.S01E01.ISO.ass"
		}
		if got[0].relPath != want || got[1].relPath != items[1].relPath || got[2].relPath != items[2].relPath {
			t.Fatalf("ISO启用=%v，结果=%v", enabled, metadataPaths(got))
		}
		if enabled {
			root := t.TempDir()
			oldPath := filepath.Join(root, items[0].relPath)
			if err := os.MkdirAll(filepath.Dir(oldPath), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(oldPath, []byte("本地字幕"), 0o644); err != nil {
				t.Fatal(err)
			}
			migrated, err := migrateLegacyMetadata(root, got[0], nil)
			if err != nil || !migrated {
				t.Fatalf("本地旧名迁移失败：%v，%v", migrated, err)
			}
			if data, err := os.ReadFile(filepath.Join(root, want)); err != nil || string(data) != "本地字幕" {
				t.Fatalf("迁移后=%q，%v", data, err)
			}
		}
	}
}

func TestStrmFilePlanPreservesLegacyISOOfOtherMedia(t *testing.T) {
	root := t.TempDir()
	legacyRelPath := "影音库/电影.strm"
	legacyURL := BuildPlayURL("", 1, "other-file", "电影.mkv", "token", false, nil)
	if err := WriteStrmFile(root, legacyRelPath, legacyURL); err != nil {
		t.Fatal(err)
	}
	writer := strmFileWriter{root: root, outputDir: "影音库", isoFilename: true, migrateISO: true, owners: scanOwnership{accountID: 1, token: "token"}}
	plan, err := writer.plan(mediaCandidate{fileID: "iso-file", fileName: "电影.iso"})
	if err != nil || plan.action != strmFileCreate || plan.legacyPath != "" {
		t.Fatalf("只应新建 ISO 链接：%+v，错误=%v", plan, err)
	}
	if action, err := writer.apply(plan); err != nil || action != strmFileCreate {
		t.Fatalf("生成 ISO 链接失败：结果=%v，错误=%v", action, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, legacyRelPath)); err != nil || string(data) != legacyURL+"\n" {
		t.Fatalf("其他媒体的旧链接应原样保留：%q，错误=%v", data, err)
	}
}

func TestMetadataSyncerMigratesAlignedISOFileWithoutDownload(t *testing.T) {
	root := t.TempDir()
	legacyRelPath := "影音库/电影/电影.nfo"
	legacyPath := filepath.Join(root, legacyRelPath)
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, []byte("metadata"), 0o644); err != nil {
		t.Fatal(err)
	}

	item := metadataItem{relPath: "影音库/电影/电影.iso.nfo", legacyRelPath: legacyRelPath}
	migrated, err := migrateLegacyMetadata(root, item, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !migrated {
		t.Fatal("expected local metadata migration")
	}
	if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
		t.Fatalf("legacy metadata still exists: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(root, item.relPath)); err != nil || string(got) != "metadata" {
		t.Fatalf("migrated metadata = %q, err=%v", got, err)
	}
}


func TestSTRMDurationFragment(t *testing.T) {
	cases := []struct {
		seconds int64
		want    string
	}{
		{0, ""},
		{-1, ""},
		{1, "#amane_duration=00:00:01"},
		{5234, "#amane_duration=01:27:14"},
		{359999, "#amane_duration=99:59:59"},
		{360000, ""},
	}
	for _, tc := range cases {
		if got := durationFragment(tc.seconds); got != tc.want {
			t.Errorf("durationFragment(%d) = %q, want %q", tc.seconds, got, tc.want)
		}
	}
}

func TestStrmWriterAppendsDurationWithoutChangingPlayURL(t *testing.T) {
	root := t.TempDir()
	writer := strmFileWriter{
		root: root, outputDir: "任务", baseURL: "https://litepan.test",
		owners: scanOwnership{accountID: 7, token: "token"},
	}
	item := mediaCandidate{fileID: "file-1", fileName: "影片.mkv", durationSec: 5234}
	plan, err := writer.plan(item)
	if err != nil {
		t.Fatal(err)
	}
	wantURL := BuildPlayURL("https://litepan.test", 7, "file-1", "影片.mkv", "token", false, nil) +
		"#amane_duration=01:27:14"
	if plan.url != wantURL {
		t.Fatalf("STRM URL = %q, want %q", plan.url, wantURL)
	}
	if _, err := writer.apply(plan); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "任务", "影片.strm"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != wantURL+"\n" {
		t.Fatalf("STRM content = %q, want %q", data, wantURL+"\n")
	}

	legacy := mediaCandidate{fileID: "file-2", fileName: "无时长.mkv"}
	legacyPlan, err := writer.plan(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if legacyPlan.url != BuildPlayURL("https://litepan.test", 7, "file-2", "无时长.mkv", "token", false, nil) {
		t.Fatalf("无时长文件的原始 URL 不应改变：%q", legacyPlan.url)
	}
}

func TestParsePlayReferenceIgnoresDurationFragment(t *testing.T) {
	url := BuildPlayURL("https://litepan.test", 7, "file-1", "影片.mkv", "token", false, nil) +
		"#amane_duration=01:27:14"
	ref, ok := ParsePlayReference(url)
	if !ok {
		t.Fatal("带时长 fragment 的播放地址应仍可解析")
	}
	if ref.AccountID != 7 || ref.FileID != "file-1" || ref.FileName != "影片.mkv" {
		t.Fatalf("播放引用被 fragment 影响：%+v", ref)
	}
}


func TestStrmWriterWritesAmaneOutputInSameGeneration(t *testing.T) {
	root := t.TempDir()
	amaneRoot := t.TempDir()
	writer := strmFileWriter{
		root: root, amaneRoot: amaneRoot, amaneEnabled: true,
		outputDir: "任务", baseURL: "https://litepan.test",
		owners: scanOwnership{accountID: 7, token: "token"},
	}
	item := mediaCandidate{fileID: "file-1", fileName: "影片.mkv", durationSec: 5234}
	plan, err := writer.plan(item)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.apply(plan); err != nil {
		t.Fatal(err)
	}
	primary, err := os.ReadFile(filepath.Join(root, "任务", "影片.strm"))
	if err != nil {
		t.Fatal(err)
	}
	secondary, err := os.ReadFile(filepath.Join(amaneRoot, "任务", "影片.strm"))
	if err != nil {
		t.Fatal(err)
	}
	if string(primary) != string(secondary) {
		t.Fatalf("双目录 STRM 内容不一致：primary=%q secondary=%q", primary, secondary)
	}
}

func TestAmaneOutputDoesNotParticipateInIncrementalMissingDecision(t *testing.T) {
	root := t.TempDir()
	amaneRoot := t.TempDir()
	writer := strmFileWriter{
		root: root, amaneRoot: amaneRoot, amaneEnabled: true,
		outputDir: "任务", mode: domain.StrmScanModeIncrementalMissing,
		owners: scanOwnership{accountID: 7, token: "token"},
	}
	if err := WriteStrmFile(root, filepath.Join("任务", "影片.strm"), "existing"); err != nil {
		t.Fatal(err)
	}
	plan, err := writer.plan(mediaCandidate{fileID: "file-1", fileName: "影片.mkv"})
	if err != nil {
		t.Fatal(err)
	}
	if plan.action != strmFileSkip {
		t.Fatalf("LitePan 原目录已存在时应跳过，action=%v", plan.action)
	}
	if _, err := writer.apply(plan); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(amaneRoot, "任务", "影片.strm")); !os.IsNotExist(err) {
		t.Fatalf("Amane 目录不应参与增量补齐判断，stat err=%v", err)
	}
}
