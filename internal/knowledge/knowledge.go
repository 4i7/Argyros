// Package knowledge builds disposable OKF v0.3 projections from canonical JSON.
// It never performs network I/O and never changes a market observation.
package knowledge

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/4i7/Argyros/internal/analysis"
	"github.com/4i7/Argyros/internal/market"
	"github.com/4i7/Argyros/internal/store"
)

const dataPath = "/data/asia-marchutan-asmodian/"
const schema = 1

type Input struct {
	Path string `json:"path"`
	SHA256 *string `json:"sha256"`
}
type Manifest struct {
	Schema int `json:"schema_version"`
	OKFVersion string `json:"okf_version"`
	MarketID int `json:"server_id"`
	ObservedAt *time.Time `json:"observed_at"`
	ReferenceAfter *time.Time `json:"reference_after"`
	ExpiredAfter *time.Time `json:"expired_after"`
	Inputs []Input `json:"inputs"`
}

type focus struct{key int64; name string}
var priorities = []focus{
	{610610016,"Radiant Odyle"},
	{610511015,"Wrathful Ego"},
	{610511013,"Wrathful Mind"},
	{610511014,"Wrathful Will"},
}

func read[T any](root,name string)(*T,Input,error){
	in:=Input{Path:dataPath+name}
	b,err:=os.ReadFile(filepath.Join(root,name))
	if errors.Is(err,os.ErrNotExist){return nil,in,nil}
	if err!=nil{return nil,in,err}
	h:=fmt.Sprintf("%x",sha256.Sum256(b));in.SHA256=&h
	var v T
	if err=json.Unmarshal(b,&v);err!=nil{return nil,in,fmt.Errorf("%s: %w",name,err)}
	return &v,in,nil
}
func ts(t time.Time)string{return t.UTC().Format(time.RFC3339Nano)}
func timestamp(t *time.Time)string{if t==nil||t.IsZero(){return "unknown"};return ts(*t)}
func num[T ~int64|~float64](p *T)string{
	if p==nil{return "unknown"}
	switch v:=any(*p).(type){case int64:return strconv.FormatInt(v,10);case float64:return strconv.FormatFloat(v,'f',-1,64)}
	return strconv.FormatFloat(float64(*p),'f',-1,64)
}
func quoted(s string)string{b,_:=json.Marshal(s);return string(b)}
// External labels are data, not Markdown or YAML syntax. Escape GFM delimiters
// and collapse whitespace, including newlines, before rendering table cells.
func cell(s string)string{
	s=strings.Join(strings.Fields(s)," ")
	r:=strings.NewReplacer("&","&amp;","<","&lt;",">","&gt;","\\","\\\\","|","\\|","[","\\[","]","\\]","*","\\*","_","\\_","`","\\`","~","\\~")
	return r.Replace(s)
}
func boolText(p *bool)string{if p==nil{return "unknown"};return strconv.FormatBool(*p)}
func header(kind,title,desc string,m Manifest,inputs []string)string{
	var b strings.Builder
	fmt.Fprintf(&b,"---\ntype: %s\ntitle: %s\ndescription: %s\nstatus: stable\ngenerated: { by: \"process:argyros-projection\" }\n",quoted(kind),quoted(title),quoted(desc))
	if m.ObservedAt!=nil{
		fmt.Fprintf(&b,"stale_after: %s\nx-argyros-observed-at: %s\nx-argyros-expired-after: %s\n",quoted(ts(*m.ReferenceAfter)),quoted(ts(*m.ObservedAt)),quoted(ts(*m.ExpiredAfter)))
	}
	fmt.Fprintf(&b,"x-argyros-server-id: 12505\nsources:\n")
	for _,p:=range inputs{
		for _,in:=range m.Inputs{if in.Path==dataPath+p&&in.SHA256!=nil{
			fmt.Fprintf(&b,"  - resource: %s\n    x-argyros-sha256: %s\n",quoted(in.Path),quoted(*in.SHA256))
		}}
	}
	fmt.Fprintf(&b,"  - resource: %s\n---\n\n",quoted("/knowledge/source.md"))
	return b.String()
}
func writeAtomic(path string,b []byte)error{
	old,e:=os.ReadFile(path);if e==nil&&bytes.Equal(old,b){return nil}
	if e!=nil&&!errors.Is(e,os.ErrNotExist){return e}
	if e=os.MkdirAll(filepath.Dir(path),0755);e!=nil{return e}
	f,e:=os.CreateTemp(filepath.Dir(path),".projection-*");if e!=nil{return e}
	defer os.Remove(f.Name())
	if _,e=f.Write(b);e!=nil{f.Close();return e}
	if e=f.Close();e!=nil{return e}
	if e=os.Chmod(f.Name(),0644);e!=nil{return e}
	return os.Rename(f.Name(),path)
}
func row(x market.Item,at time.Time)string{
	state:="not_listed"
	if x.Listed==nil{state="unknown"}else if *x.Listed{state="listed"}
	if x.CapturedAt==nil||!x.CapturedAt.Equal(at){state+="; not current"}
	// Do not present a stale or unlisted price as a current ask.
	ask,listings,change,basis:="unknown","unknown","unknown","unknown"
	if x.CapturedAt!=nil&&x.CapturedAt.Equal(at){
		listings=num(x.Listings)
		if x.Listed!=nil&&*x.Listed{ask=num(x.Price);change=num(x.ChangePct);basis=num(x.ChangeBasisSeconds)}
	}
	return fmt.Sprintf("| %d | %s | %s | %s | %s | %s | %s | %s |\n",x.Key,cell(x.Name),ask,listings,change,basis,timestamp(x.CapturedAt),state)
}
func tableHeader()string{return "| Item ID | Name | Current ask (Kinah) | Listings | Source change % | Basis seconds | Captured UTC | Row state |\n| --- | --- | ---: | ---: | ---: | ---: | --- | --- |\n"}

func Render(root string)(map[string][]byte,error){
	status,si,e:=read[store.Status](root,"status.json");if e!=nil{return nil,e}
	snap,li,e:=read[market.Snapshot](root,"latest.json");if e!=nil{return nil,e}
	hist,hi,e:=read[analysis.HistoryReport](root,"history-summary.json");if e!=nil{return nil,e}
	report,ri,e:=read[analysis.Report](root,"report.json");if e!=nil{return nil,e}
	m:=Manifest{Schema:schema,OKFVersion:"0.3",MarketID:12505,Inputs:[]Input{si,li,ri,hi}}
	if status!=nil&&(status.Source!=market.Source||status.Schema!=1){return nil,fmt.Errorf("unexpected status identity")}
	if snap!=nil{
		if snap.Source!=market.Source||snap.Schema!=1||snap.ServerID!=12505||snap.Region!="AS"||snap.Faction!="Asmodian"||snap.Server!="Marchutan"||snap.Currency!="Kinah"||snap.ObservedAt.IsZero(){return nil,fmt.Errorf("unexpected snapshot identity")}
		t:=snap.ObservedAt.UTC();ref:=t.Add(market.MaxAge);exp:=t.Add(3*time.Hour)
		m.ObservedAt=&t;m.ReferenceAfter=&ref;m.ExpiredAfter=&exp
		if status!=nil&&(status.LatestObservedAt==nil||!status.LatestObservedAt.Equal(t)){return nil,fmt.Errorf("status and snapshot disagree")}
	}
	if snap==nil&&status!=nil&&status.LatestObservedAt!=nil{return nil,fmt.Errorf("status references missing snapshot")}
	// A failed analysis may leave old derived JSON. Do not project it as current.
	reportOK:=snap!=nil&&report!=nil&&report.Schema==1&&report.Source==snap.Source&&report.ServerID==snap.ServerID&&report.ObservedAt.Equal(snap.ObservedAt)
	histOK:=snap!=nil&&hist!=nil&&hist.Schema==1&&hist.Source==snap.Source&&hist.ServerID==snap.ServerID&&hist.ObservedAt.Equal(snap.ObservedAt)
	out:=map[string][]byte{}
	var brief strings.Builder
	brief.WriteString(header("Market Observation","Current market brief","Compact observation and collection state; not a trading recommendation.",m,[]string{"status.json","latest.json","report.json","history-summary.json"}))
	brief.WriteString("# Decision context\n\nMarket: Asia / Asmodian / Marchutan (12505), local materials, Kinah. [Read the contract](../reader-contract.md).\n\n")
	if status==nil{brief.WriteString("Collection attempt: unknown.\n\n")}else{
		fmt.Fprintf(&brief,"| Collector outcome | Attempt UTC | Next allowed UTC | HTTP status |\n| --- | --- | --- | --- |\n| %s | %s | %s | %d |\n\n",cell(status.Outcome),ts(status.AttemptedAt),ts(status.NextAllowedAt),status.HTTPStatus)
		brief.WriteString("An unsuccessful collection does not imply unchanged prices. Exact error is in the canonical status file.\n\n")
	}
	items:=map[int64]market.Item{}
	if snap==nil{
		brief.WriteString("**No accepted market observation.** Prices and quantities are unknown. Do not issue a purchase recommendation.\n\n")
	}else{
		for _,x:=range snap.Items{items[x.Key]=x}
		r:=analysis.Build(*snap,snap.FetchedAt)
		fmt.Fprintf(&brief,"Observed UTC: %s. Fetched UTC: %s. Reference-only from %s; no immediate purchase advice from %s. Evaluate against the reader's current clock.\n\nRows: %d; listed: %d; listed at this observation: %d; rows with timestamped sales aggregate: %d. Listing count is not inventory units.\n\n",ts(snap.ObservedAt),ts(snap.FetchedAt),ts(*m.ReferenceAfter),ts(*m.ExpiredAfter),r.Total,r.Listed,r.CurrentRows,r.SalesStatsRows)
		if c:=snap.Coverage;c!=nil{fmt.Fprintf(&brief,"Source rows: %d; accepted: %d; rejected: %d; listing presence derived from captured counts: %d; unknown listing state: %d. Rejected and unknown rows are not evidence of no listings; inspect latest.json coverage.\n\n",c.SourceRows,c.AcceptedRows,len(c.Rejected),c.DerivedListedRows,c.UnknownListedRows)}
		brief.WriteString("# Focus prices\n\n"+tableHeader())
		for _,f:=range priorities{if x,ok:=items[f.key];ok{brief.WriteString(row(x,snap.ObservedAt))}else{fmt.Fprintf(&brief,"| %d | %s | unknown | unknown | unknown | unknown | unknown | absent row |\n",f.key,cell(f.name))}}
		brief.WriteString("\n")
	}
	fmt.Fprintf(&brief,"Derived report aligned: %t. Historical summary aligned: %t.\n\n",reportOK,histOK)
	if reportOK{
		brief.WriteString("# Screened signals\n\nThese are observed ask anomalies, not executable opportunities.\n\n| ID | Item | Classification | Ask | Listings |\n| --- | --- | --- | ---: | ---: |\n")
		sigs:=append([]analysis.Signal(nil),report.Signals...)
		sort.Slice(sigs,func(i,j int)bool{
			// Prefer thin-book hazards, then larger absolute changes; stable key tie-break.
			a,b:=sigs[i],sigs[j];if (a.Classification=="thin_listing_risk")!=(b.Classification=="thin_listing_risk"){return a.Classification=="thin_listing_risk"}
			var av,bv float64
			if a.ChangePct!=nil{av=*a.ChangePct;if av<0{av=-av}}
			if b.ChangePct!=nil{bv=*b.ChangePct;if bv<0{bv=-bv}}
			if av!=bv{return av>bv};return a.ItemKey<b.ItemKey
		})
		for i,s:=range sigs{if i>=12{break};fmt.Fprintf(&brief,"| %d | %s | %s | %s | %d |\n",s.ItemKey,cell(s.Name),cell(s.Classification),strconv.FormatFloat(s.Ask,'f',-1,64),s.Listings)}
		fmt.Fprintf(&brief,"\nShowing up to 12 of %d signals; full detail in canonical report.json.\n\n",len(sigs))
	}
	brief.WriteString("# Limits and navigation\n\nWorld asks, executable depth and complete recipes are not verified. Read [catalog](catalog.md), [economic assumptions](../economics.md), [research gaps](../research-gaps.md), and [input manifest](manifest.json).\n")
	out["overview.md"]=[]byte(brief.String())
	var cat strings.Builder
	cat.WriteString(header("Market Catalog","Materials catalog","One compact row per collected item; absence is not zero.",m,[]string{"latest.json"}))
	cat.WriteString("# Current materials\n\n"+tableHeader())
	if snap!=nil{rows:=append([]market.Item(nil),snap.Items...);sort.Slice(rows,func(i,j int)bool{return rows[i].Key<rows[j].Key});for _,x:=range rows{cat.WriteString(row(x,snap.ObservedAt))}}
	if snap==nil{cat.WriteString("\nNo accepted observation.\n")}
	cat.WriteString("\nSee [overview](overview.md). Row timestamps and exact numerical values remain in canonical JSON.\n")
	out["catalog.md"]=[]byte(cat.String())
	var idx strings.Builder
	idx.WriteString("# Market views\n\n* [Overview](overview.md) - Current state, freshness and priority prices.\n* [Catalog](catalog.md) - Compact material rows.\n* [Manifest](manifest.json) - Source presence and SHA-256 digests.\n\n# Focus items\n\n")
	for _,f:=range priorities{
		name:=fmt.Sprintf("item-%d.md",f.key)
		fmt.Fprintf(&idx,"* [%s](%s) - Item ID %d and observed statistics.\n",f.name,name,f.key)
		var d strings.Builder
		d.WriteString(header("Market Item",f.name,"Latest asking-price evidence and observed windows.",m,[]string{"latest.json","history-summary.json"}))
		fmt.Fprintf(&d,"# Identity\n\nItem ID: %d. [Source item](https://aion2.exchange/items/%d). [Market](../market.md).\n\n",f.key,f.key)
		if x,ok:=items[f.key];ok{
			fmt.Fprintf(&d,"Captured UTC: %s; listed: %s. Sales aggregate units: %s; average sale price: %s; stats fetch UTC: %s. These are not individual sales.\n\n",timestamp(x.CapturedAt),boolText(x.Listed),num(x.UnitsSold),num(x.SoldAvgPrice),timestamp(x.StatsFetchedAt))
			d.WriteString(tableHeader()+row(x,snap.ObservedAt)+"\n")
		}else{d.WriteString("No accepted row for this item. Price and availability unknown.\n\n")}
		d.WriteString("# Observed history\n\n")
		found:=false
		if histOK{for _,h:=range hist.Items{if h.Key!=f.key{continue};found=true
			d.WriteString("| Window | Samples | First UTC | Last UTC | Min | Median | Max | Observed change % |\n| --- | ---: | --- | --- | ---: | ---: | ---: | ---: |\n")
			for _,w:=range h.Windows{fmt.Fprintf(&d,"| %s | %d | %s | %s | %s | %s | %s | %s |\n",cell(w.Duration),w.Samples,timestamp(w.FirstAt),timestamp(w.LastAt),num(w.Min),num(w.Median),num(w.Max),num(w.ChangePct))}
		}}
		if !found{d.WriteString("No aligned history summary.\n")}
		d.WriteString("\nWindows contain available samples only; no synthetic backfill or claim of full coverage. See [economic assumptions](../economics.md).\n")
		out[name]=[]byte(d.String())
	}
	out["index.md"]=[]byte(idx.String())
	b,e:=json.MarshalIndent(m,"","  ");if e!=nil{return nil,e};out["manifest.json"]=append(b,'\n')
	return out,nil
}

func Generate(root,out string,check bool)error{
	files,e:=Render(root);if e!=nil{return e}
	names:=make([]string,0,len(files));for name:=range files{names=append(names,name)};sort.Strings(names)
	for _,name:=range names{
		path:=filepath.Join(out,name);want:=files[name]
		if check{b,e:=os.ReadFile(path);if e!=nil{return e};if !bytes.Equal(b,want){return fmt.Errorf("projection mismatch: %s",path)}}else if e=writeAtomic(path,want);e!=nil{return e}
	}
	return nil
}
