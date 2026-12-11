package site

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/4i7/Argyros/internal/market"
	"github.com/4i7/Argyros/internal/store"
)

func TestItemFreshnessUsesEachSourceTimestamp(t *testing.T) {
	root, out := t.TempDir(), t.TempDir()
	at := time.Date(2026, 12, 11, 13, 44, 0, 0, time.UTC)
	s, err := market.Decode([]byte(`{"total":2,"limit":1000,"offset":0,"window":"1h","items":[
		{"item_key":610610016,"name":"New","price":1000,"listings":5,"captured_at":"2026-12-11T13:44:00Z","listed":true},
		{"item_key":610511013,"name":"Old","price":9200,"listings":5,"captured_at":"2026-12-11T08:44:00Z","listed":true}
	]}`), at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(filepath.Join(root, dataDir), s); err != nil {
		t.Fatal(err)
	}
	if err := Build(root, out, ""); err != nil {
		t.Fatal(err)
	}
	for _, file := range []struct{ page, start, end string }{
		{"index.html", `<a class="itemcard" href="item-610511013.html">`, "</a>"},
		{"materials.html", `<tr data-id="610511013"`, "</tr>"},
	} {
		raw, err := os.ReadFile(filepath.Join(out, file.page))
		if err != nil {
			t.Fatal(err)
		}
		section := regexp.MustCompile(regexp.QuoteMeta(file.start) + ".*?" + regexp.QuoteMeta(file.end)).FindString(string(raw))
		if !strings.Contains(section, `data-observed="2026-12-11T08:44:00Z"`) ||
			strings.Contains(section, "2026-12-11T13:44:00Z") || strings.Contains(section, "9,200") {
			t.Fatalf("%s: historical item borrowed newer clock or quote: %s", file.page, section)
		}
	}
	raw, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{`datetime="2026-12-11T13:44:00Z"`, "素材の観測日時不明"} {
		if !strings.Contains(string(raw), needle) {
			t.Fatalf("missing %q", needle)
		}
	}
}
