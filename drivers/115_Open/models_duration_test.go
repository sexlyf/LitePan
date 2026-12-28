package pan115open

import (
	"encoding/json"
	"testing"
)

func TestFileToItemReadsPlayLongFromListEntry(t *testing.T) {
	var entry fileEntry
	if err := json.Unmarshal([]byte(`{
		"fid": "video-1",
		"fn": "影片.mkv",
		"fc": "1",
		"play_long": 5234
	}`), &entry); err != nil {
		t.Fatal(err)
	}
	item := fileToItem(entry)
	if item.DurationSec != 5234 {
		t.Fatalf("DurationSec = %d, want 5234", item.DurationSec)
	}
	if item.ID != "video-1" || item.Name != "影片.mkv" {
		t.Fatalf("file identity changed: %+v", item)
	}
}
