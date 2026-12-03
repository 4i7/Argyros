package knowledge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/4i7/Argyros/internal/analysis"
	"github.com/4i7/Argyros/internal/market"
	"github.com/4i7/Argyros/internal/store"
)
func TestNoSnapshot(t *testing.T){
	root,out:=t.TempDir(),t.TempDir()
	if err:=Generate(root,out,false);err!=nil{t.Fatal(err)}
	if err:=Generate(root,out,true);err!=nil{t.Fatal(err)}
	b,e:=os.ReadFile(filepath.Join(out,"overview.md"));if e!=nil||!bytes.Contains(b,[]byte("No accepted market observation"))||bytes.Contains(b,[]byte("stale_after:")){t.Fatalf("%s %v",b,e)}
	if e=os.WriteFile(filepath.Join(out,"overview.md"),[]byte("edited"),0644);e!=nil{t.Fatal(e)}
	if Generate(root,out,true)==nil{t.Fatal("tampering undetected")}
}
func TestProjectionEvidence(t *testing.T){
	root:=t.TempDir()
	at:=time.Date(2026,12,2,12,10,50,0,time.UTC)
	body:=[]byte(`{"total":2,"limit":1000,"offset":0,"window":"1h","items":[{"item_key":610610016,"name":"Radiant Odyle","price":146666.25,"listings":5,"captured_at":"2026-12-02T12:10:50Z","listed":true},{"item_key":7,"name":"x | <tag>\n[link]","price":200,"listings":2,"captured_at":"2026-12-02T11:10:50Z","listed":true}]}`)
	s,e:=market.Decode(body,at.Add(time.Minute));if e!=nil{t.Fatal(e)}
	if _,e=store.Save(root,s);e!=nil{t.Fatal(e)}
	status:=store.Status{Schema:1,Source:market.Source,LatestObservedAt:&at,Outcome:"fetch_failed",AttemptedAt:at.Add(time.Hour),NextAllowedAt:at.Add(3*time.Hour)}
	if e=store.SaveStatus(root,status);e!=nil{t.Fatal(e)}
	r:=analysis.Build(s,at.Add(time.Minute));if e=store.Write(filepath.Join(root,"report.json"),r);e!=nil{t.Fatal(e)}
	h,e:=analysis.BuildHistory(root,s);if e!=nil{t.Fatal(e)}
	if e=store.Write(filepath.Join(root,"history-summary.json"),h);e!=nil{t.Fatal(e)}
	f,e:=Render(root);if e!=nil{t.Fatal(e)}
	var m Manifest;if e=json.Unmarshal(f["manifest.json"],&m);e!=nil{t.Fatal(e)}
	if !m.ReferenceAfter.Equal(at.Add(time.Hour))||!m.ExpiredAfter.Equal(at.Add(3*time.Hour))||m.Inputs[1].SHA256==nil{t.Fatalf("%+v",m)}
	if !strings.Contains(string(f["item-610610016.md"]),"146666.25")||!strings.Contains(string(f["overview.md"]),`fetch\_failed`){t.Fatalf("evidence lost: %s",f["overview.md"])}
	if !strings.Contains(string(f["catalog.md"]),`x \| &lt;tag&gt; \[link\] | unknown | unknown | unknown | unknown | 2026-12-02T11:10:50Z | listed; not current`){t.Fatalf("unexpected catalog %s",f["catalog.md"])}
	again,e:=Render(root);if e!=nil{t.Fatal(e)}
	for k,v:=range f{if !bytes.Equal(v,again[k]){t.Fatalf("nondeterministic %s",k)}}
	r.ObservedAt=at.Add(-time.Hour)
	if e=store.Write(filepath.Join(root,"report.json"),r);e!=nil{t.Fatal(e)}
	f,e=Render(root);if e!=nil||!strings.Contains(string(f["overview.md"]),"Derived report aligned: false"){t.Fatalf("stale report accepted %v",e)}
	status.LatestObservedAt=nil
	if e=store.SaveStatus(root,status);e!=nil{t.Fatal(e)}
	if _,e=Render(root);e==nil{t.Fatal("inconsistent snapshot accepted")}
}
