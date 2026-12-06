package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/4i7/Argyros/internal/market"
	"github.com/4i7/Argyros/internal/store"
)
func TestEmptySite(t *testing.T){
	root,out:=t.TempDir(),t.TempDir()
	if e:=Build(root,out,"");e!=nil{t.Fatal(e)}
	for _,name:=range []string{"index.html","materials.html","analysis.html","guide.html","item-610610016.html","style.css","app.js","build.json"}{if _,e:=os.Stat(filepath.Join(out,name));e!=nil{t.Fatal(e)}}
	b,_:=os.ReadFile(filepath.Join(out,"index.html"))
	if !strings.Contains(string(b),"未公開")||!strings.Contains(string(b),"API観測が未保存です"){t.Fatal("empty state missing")}
}
func TestObservedAndAI(t *testing.T){
	root,out:=t.TempDir(),t.TempDir()
	at:=time.Date(2026,12,3,1,10,0,0,time.UTC);later:=at.Add(20*time.Minute)
	s,e:=market.Decode([]byte(`{"total":2,"limit":1000,"offset":0,"window":"1h","items":[{"item_key":610610016,"name":"<script>alert(1)</script>","price":146666.25,"listings":5,"captured_at":"2026-12-03T01:10:00Z","listed":true},{"item_key":7,"name":"old","price":12345,"listings":3,"captured_at":"2026-12-03T00:10:00Z","listed":true}]}`),later);if e!=nil{t.Fatal(e)}
	if _,e=store.Save(filepath.Join(root,dataDir),s);e!=nil{t.Fatal(e)}
	r:=AIReport{Schema:1,SourceCommit:strings.Repeat("a",40),AnalyzedAt:later,ObservedAt:&at,Outcome:"market_analysis",Summary:"<script>alert(2)</script>",Findings:[]Finding{{Title:"観測",Detail:"出品価格のみ"}},Limitations:[]string{"板未取得"}}
	if e=store.Write(filepath.Join(root,"intelligence","2026-12-03","01.json"),r);e!=nil{t.Fatal(e)}
	if e=Build(root,out,r.SourceCommit);e!=nil{t.Fatal(e)}
	b,_:=os.ReadFile(filepath.Join(out,"materials.html"));if strings.Contains(string(b),"12,345")||strings.Contains(string(b),"<script>alert(1)")||!strings.Contains(string(b),"146,666.25"){t.Fatalf("wrong rows: %s",b)}
	b,_=os.ReadFile(filepath.Join(out,r.Slug()));if strings.Contains(string(b),"<script>alert(2)")||!strings.Contains(string(b),"板未取得"){t.Fatal("unsafe or missing analysis")}
	r.Outcome="unknown";if e=store.Write(filepath.Join(root,"intelligence","2026-12-03","01.json"),r);e!=nil{t.Fatal(e)}
	if e=Build(root,out,"");e==nil{t.Fatal("accepted invalid analysis")}
}

func TestSupplementalAndQuietReport(t *testing.T){
	root,out:=t.TempDir(),t.TempDir()
	at:=time.Date(2026,12,3,0,15,0,0,time.UTC)
	r:=Reference{Schema:1,Source:referenceSource,ServerID:12505,ObservedAt:at,UpdatedAt:at.Add(time.Hour),Items:[]ReferenceItem{{610610016,"850.0K","+15%"}}}
	if e:=store.Write(filepath.Join(root,"data","reference","kinah-ledger.json"),r);e!=nil{t.Fatal(e)}
	old:=AIReport{Schema:1,SourceCommit:strings.Repeat("a",40),AnalyzedAt:at.Add(time.Hour),ObservedAt:&at,Outcome:"market_analysis",Summary:"実質分析"}
	quiet:=old;quiet.AnalyzedAt=at.Add(2*time.Hour);quiet.Outcome="no_update";quiet.Summary="新規観測なし";quiet.Reference=&r
	for _,report:=range []AIReport{old,quiet}{if e:=store.Write(filepath.Join(root,"intelligence",report.AnalyzedAt.UTC().Format("2006-01-02/15")+".json"),report);e!=nil{t.Fatal(e)}}
	if e:=Build(root,out,"");e!=nil{t.Fatal(e)}
	for _,name:=range []string{"index.html","materials.html","item-610610016.html"}{
		b,e:=os.ReadFile(filepath.Join(out,name));if e!=nil||!strings.Contains(string(b),"850.0K")||!strings.Contains(string(b),"補助情報源の参考価格"){t.Fatalf("missing reference %s %v",name,e)}
	}
	b,_:=os.ReadFile(filepath.Join(out,"index.html"));if !strings.Contains(string(b),"実質分析")||!strings.Contains(string(b),"API観測が未保存です"){t.Fatal("quiet report hid analysis or fabricated API data")}
	r.ServerID=1;if e:=store.Write(filepath.Join(root,"data","reference","kinah-ledger.json"),r);e!=nil{t.Fatal(e)}
	if e:=Build(root,out,"");e==nil{t.Fatal("accepted wrong reference market")}
}

func TestBilingualSite(t *testing.T) {
 root,out:=t.TempDir(),t.TempDir()
 cat:=NameCatalog{Schema:1,Scope:"test",Items:[]ItemName{{ID:610610016,EN:"Radiant Odyle",JA:"煌めくオード",Source:"https://aion2pedia.com/ja/db/item/610610016/",Verification:"third_party_client_data"}}}
 if e:=store.Write(filepath.Join(root,"data","localization","items.json"),cat);e!=nil{t.Fatal(e)}
 at:=time.Date(2026,12,3,1,10,0,0,time.UTC)
 s,e:=market.Decode([]byte(`{"total":1,"limit":1000,"offset":0,"window":"1h","items":[{"item_key":610610016,"name":"Radiant Odyle","price":780000,"listings":36,"captured_at":"2026-12-03T01:10:00Z","listed":true}]}`),at);if e!=nil{t.Fatal(e)}
 if _,e=store.Save(filepath.Join(root,dataDir),s);e!=nil{t.Fatal(e)}
 r:=AIReport{Schema:1,SourceCommit:strings.Repeat("a",40),AnalyzedAt:at,ObservedAt:&at,Outcome:"market_analysis",Summary:"Radiant Odyle"}
 if e=store.Write(filepath.Join(root,"intelligence","2026-12-03","01.json"),r);e!=nil{t.Fatal(e)}
 if e=Build(root,out,r.SourceCommit);e!=nil{t.Fatal(e)}
 for _,name:=range []string{"index.html","materials.html","item-610610016.html",r.Slug()} {
  b,e:=os.ReadFile(filepath.Join(out,name));if e!=nil{t.Fatal(e)}
  if !strings.Contains(string(b),"煌めくオード")||!strings.Contains(string(b),"Radiant Odyle"){t.Fatalf("missing bilingual name in %s",name)}
 }
}

func TestArchivedSupplementalUnicodeMinus(t *testing.T) {
	at := time.Date(2026, 12, 5, 17, 0, 0, 0, time.UTC)
	r := Reference{Schema: 1, Source: referenceSource, ServerID: 12505, ObservedAt: at, UpdatedAt: at,
		Items: []ReferenceItem{{ItemID: 610511013, DisplayedAsk: "4.20M", Change24h: "\u22123%"}}}
	report := AIReport{Schema: 1, SourceCommit: strings.Repeat("a", 40), AnalyzedAt: at, Outcome: "no_update", Summary: "archived observation", Reference: &r}
	root := t.TempDir()
	path := filepath.Join(root, "intelligence", "2026-12-05", "17.json")
	if err := store.Write(path, report); err != nil { t.Fatal(err) }
	if rows, err := Reports(root); err != nil || len(rows) != 1 || rows[0].Reference == nil || len(rows[0].Reference.Items) != 1 || rows[0].Reference.Items[0].Change24h != "\u22123%" {
		t.Fatalf("archived sign must remain unchanged: %+v, %v", rows, err)
	}
	for _, rejected := range []string{"+\u22123%", "\u20133%", "\u22123", "\u2212 3%"} {
		r.Items[0].Change24h = rejected
		if validateReference(r) == nil { t.Fatalf("accepted malformed change %q", rejected) }
	}
}
