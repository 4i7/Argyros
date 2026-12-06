// Package site renders a Japanese, read-only view of repository evidence.
package site

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/4i7/Argyros/internal/analysis"
	"github.com/4i7/Argyros/internal/market"
	"github.com/4i7/Argyros/internal/store"
)

//go:embed page.html style.css app.js
var assets embed.FS

const dataDir = "data/asia-marchutan-asmodian"
const repoURL = "https://github.com/4i7/Argyros"
var shaPattern = regexp.MustCompile("^[a-f0-9]{40}$")
var slotPattern = regexp.MustCompile("^[0-9]{4}-[0-9]{2}-[0-9]{2}/[0-9]{2}\\.json$")
var jst = time.FixedZone("JST",9*3600)

type Finding struct {
	Title string `json:"title"`
	Detail string `json:"detail"`
	ItemID *int64 `json:"item_id"`
}
// Reference is an explicitly separate, possibly rounded HTML observation.
// It never enters the API snapshot or its price/history calculations.
type ReferenceItem struct {
	ItemID int64 `json:"item_id"`
	DisplayedAsk string `json:"displayed_ask"`
	Change24h string `json:"change_24h"`
}
type Reference struct {
	Schema int `json:"schema_version"`
	Source string `json:"source"`
	ServerID int `json:"server_id"`
	ObservedAt time.Time `json:"observed_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Items []ReferenceItem `json:"items"`
}
const referenceSource = "https://kinahledger.com/servers/asia-marchutan-asmodian"
var askPattern=regexp.MustCompile("^[0-9][0-9,]*(\\.[0-9]+)?[KM]?$")
var changePattern=regexp.MustCompile(`^[+\-\x{2212}]?[0-9]+(\.[0-9]+)?%$`)

func validateReference(r Reference)error{
	if r.Schema!=1||r.Source!=referenceSource||r.ServerID!=12505||r.ObservedAt.IsZero()||r.UpdatedAt.Before(r.ObservedAt)||len(r.Items)==0||len(r.Items)>len(focusKeys){return fmt.Errorf("invalid supplemental observation")}
	seen:=map[int64]bool{}
	for _,x:=range r.Items{
		if _,ok:=focusNames[x.ItemID];!ok||seen[x.ItemID]||!askPattern.MatchString(x.DisplayedAsk)||(x.Change24h!=""&&!changePattern.MatchString(x.Change24h)){return fmt.Errorf("invalid supplemental item")}
		seen[x.ItemID]=true
	}
	return nil
}
func(r ReferenceItem) Label()string{return focusNames[r.ItemID]}
func(r ReferenceItem) Link()string{return fmt.Sprintf("item-%d.html",r.ItemID)}
type AIReport struct {
	Schema int `json:"schema_version"`
	SourceCommit string `json:"source_commit"`
	AnalyzedAt time.Time `json:"analyzed_at"`
	ObservedAt *time.Time `json:"observed_at"`
	Outcome string `json:"outcome"`
	Summary string `json:"summary"`
	Findings []Finding `json:"findings"`
	Limitations []string `json:"limitations"`
	Reference *Reference `json:"reference,omitempty"`
}
func (r AIReport) Slug() string { return "analysis-"+r.AnalyzedAt.UTC().Format("20060102-15")+".html" }
func (r AIReport) SourceURL() string { return repoURL+"/tree/"+r.SourceCommit }
func (r AIReport) Label() string {
	switch r.Outcome {
	case "market_analysis": return "市場分析"
	case "no_update": return "有意な更新なし"
	case "coverage_issue": return "取得・根拠の制約"
	default: return "不明"
	}
}
func validateReport(r AIReport, path string) error {
	if r.Reference!=nil{if e:=validateReference(*r.Reference);e!=nil{return e};if r.Reference.ObservedAt.After(r.AnalyzedAt.Add(2*time.Minute))||r.Reference.UpdatedAt.After(r.AnalyzedAt.Add(2*time.Minute)){return fmt.Errorf("supplemental observation is in the future: %s",path)}}
	if r.Schema!=1 || !shaPattern.MatchString(r.SourceCommit) || r.AnalyzedAt.IsZero() ||
		r.AnalyzedAt.UTC().Format("2006-01-02/15")+".json"!=path {
		return fmt.Errorf("invalid analysis identity: %s",path)
	}
	if r.Outcome!="market_analysis" && r.Outcome!="no_update" && r.Outcome!="coverage_issue" { return fmt.Errorf("invalid analysis outcome: %s",path) }
	if strings.TrimSpace(r.Summary)=="" || len(r.Summary)>4000 || len(r.Findings)>20 || len(r.Limitations)>20 { return fmt.Errorf("invalid analysis content: %s",path) }
	if r.Outcome=="market_analysis" && r.ObservedAt==nil { return fmt.Errorf("market analysis lacks observation: %s",path) }
	if r.ObservedAt!=nil && (r.ObservedAt.IsZero() || r.ObservedAt.After(r.AnalyzedAt.Add(2*time.Minute))) {return fmt.Errorf("invalid observation time: %s",path)}
	for _,f:=range r.Findings{if strings.TrimSpace(f.Title)==""||strings.TrimSpace(f.Detail)==""||len(f.Title)>400||len(f.Detail)>6000||(f.ItemID!=nil&&*f.ItemID<=0){return fmt.Errorf("invalid finding: %s",path)}}
	for _,s:=range r.Limitations{if strings.TrimSpace(s)==""||len(s)>2000{return fmt.Errorf("invalid limitation: %s",path)}}
	return nil
}
func Reports(root string)([]AIReport,error){
	dir:=filepath.Join(root,"intelligence")
	var out []AIReport
	err:=filepath.WalkDir(dir,func(path string,d fs.DirEntry,err error)error{
		if err!=nil{if path==dir&&errors.Is(err,os.ErrNotExist){return nil};return err}
		if d.IsDir(){return nil}
		if filepath.Ext(path)!=".json"{return nil}
		rel,e:=filepath.Rel(dir,path);if e!=nil{return e};rel=filepath.ToSlash(rel)
		if !slotPattern.MatchString(rel)||d.Type()&os.ModeSymlink!=0{return fmt.Errorf("invalid report path: %s",rel)}
		info,e:=d.Info();if e!=nil{return e};if info.Size()>256<<10{return fmt.Errorf("report too large: %s",rel)}
		r,e:=store.Read[AIReport](path);if e!=nil{return e}
		if e=validateReport(r,rel);e!=nil{return e}
		out=append(out,r);return nil
	})
	sort.Slice(out,func(i,j int)bool{return out[i].AnalyzedAt.After(out[j].AnalyzedAt)})
	return out,err
}
type Row struct{
	Item market.Item
	Current bool
	Focus bool
	Label string
}
func (r Row) Link()string{return fmt.Sprintf("item-%d.html",r.Item.Key)}
func (r Row) State()string{
	if !r.Current{return "旧観測・未取得"}
	if r.Item.Listed==nil{return "不明"}
	if !*r.Item.Listed{return "出品なし"}
	return "出品あり"
}
type Page struct{
	Names map[int64]ItemName
	Kind,Title,Ref string
	Status *store.Status
	Snapshot *market.Snapshot
	Report *analysis.Report
	History *analysis.HistoryReport
	Rows,Focus []Row
	Reports []AIReport
	LatestAI,LatestMarketAI,Article *AIReport
	Reference *Reference
	ItemReference *ReferenceItem
	Item *Row
	Windows []analysis.Window
	Signals []analysis.Signal
}
func (p Page) SourceURL()string{if p.Ref==""{return repoURL};return repoURL+"/tree/"+p.Ref}
func read[T any](root,name string)(*T,error){
	v,e:=store.Read[T](filepath.Join(root,dataDir,name))
	if errors.Is(e,os.ErrNotExist){return nil,nil};if e!=nil{return nil,e};return &v,nil
}
var focusNames=map[int64]string{610610016:"Radiant Odyle",610511015:"Wrathful Ego",610511013:"Wrathful Mind",610511014:"Wrathful Will"}
var focusKeys=[]int64{610610016,610511015,610511013,610511014}
func Load(root,ref string)(Page,error){
	p:=Page{Ref:ref}
	if ref!=""&&!shaPattern.MatchString(ref){return p,fmt.Errorf("invalid source ref")}
	var e error
	if p.Names,e=loadNames(root);e!=nil{return p,e}
	if p.Status,e=read[store.Status](root,"status.json");e!=nil{return p,e}
	if p.Snapshot,e=read[market.Snapshot](root,"latest.json");e!=nil{return p,e}
	if p.Report,e=read[analysis.Report](root,"report.json");e!=nil{return p,e}
	if p.History,e=read[analysis.HistoryReport](root,"history-summary.json");e!=nil{return p,e}
	if p.Status!=nil&&(p.Status.Schema!=1||p.Status.Source!=market.Source){return p,fmt.Errorf("invalid collector identity")}
	if s:=p.Snapshot;s!=nil{
		if s.Schema!=1||s.Source!=market.Source||s.ServerID!=12505||s.Region!="AS"||s.Faction!="Asmodian"||s.Server!="Marchutan"||s.Currency!="Kinah"||s.ObservedAt.IsZero(){return p,fmt.Errorf("invalid market identity")}
		if p.Status!=nil&&(p.Status.LatestObservedAt==nil||!p.Status.LatestObservedAt.Equal(s.ObservedAt)){return p,fmt.Errorf("snapshot and status disagree")}
		if p.Report!=nil&&(p.Report.Schema!=1||p.Report.ServerID!=s.ServerID||p.Report.Source!=s.Source||!p.Report.ObservedAt.Equal(s.ObservedAt)){p.Report=nil}
		if p.History!=nil&&(p.History.Schema!=1||p.History.ServerID!=s.ServerID||p.History.Source!=s.Source||!p.History.ObservedAt.Equal(s.ObservedAt)){p.History=nil}
		seen:=map[int64]bool{}
		for _,x:=range s.Items{
			if x.Key<=0||seen[x.Key]{return p,fmt.Errorf("invalid item key")};seen[x.Key]=true
			label,focus:=focusNames[x.Key];if !focus{label=x.Name}
			p.Rows=append(p.Rows,Row{x,x.CapturedAt!=nil&&x.CapturedAt.Equal(s.ObservedAt),focus,label})
		}
		sort.Slice(p.Rows,func(i,j int)bool{return p.Rows[i].Item.Key<p.Rows[j].Item.Key})
		if p.Report!=nil{p.Signals=append([]analysis.Signal(nil),p.Report.Signals...);analysis.SortSignals(p.Signals)}
	}else{
		if p.Status!=nil&&p.Status.LatestObservedAt!=nil{return p,fmt.Errorf("status references absent snapshot")}
		p.Report=nil;p.History=nil
	}
	for _,key:=range focusKeys{
		found:=false
		for _,row:=range p.Rows{if row.Item.Key==key{p.Focus=append(p.Focus,row);found=true;break}}
		if !found{p.Focus=append(p.Focus,Row{Item:market.Item{Key:key,Name:focusNames[key]},Focus:true,Label:focusNames[key]})}
	}
	if p.Reports,e=Reports(root);e!=nil{return p,e}
	if len(p.Reports)>0{p.LatestAI=&p.Reports[0]}
	// Keep the last substantive analysis visible even when subsequent checks are quiet.
	for i:=range p.Reports{if p.Reports[i].Outcome=="market_analysis"{p.LatestMarketAI=&p.Reports[i];break}}
	seed,e:=store.Read[Reference](filepath.Join(root,"data","reference","kinah-ledger.json"))
	if e==nil{if e=validateReference(seed);e!=nil{return p,e};p.Reference=&seed}else if !errors.Is(e,os.ErrNotExist){return p,e}
	for i:=range p.Reports{
		r:=p.Reports[i].Reference
		if r!=nil&&(p.Reference==nil||r.ObservedAt.After(p.Reference.ObservedAt)||(r.ObservedAt.Equal(p.Reference.ObservedAt)&&r.UpdatedAt.After(p.Reference.UpdatedAt))){p.Reference=r}
	}
	return p,nil
}
func timeText(t time.Time)string{if t.IsZero(){return "未取得"};return t.In(jst).Format("2006/01/02 15:04:05")}
func ptrTime(t *time.Time)string{if t==nil{return "未取得"};return timeText(*t)}
func iso(t time.Time)string{return t.UTC().Format(time.RFC3339Nano)}
func price(n *float64)string{if n==nil{return "—"};return group(strconv.FormatFloat(*n,'f',-1,64))}
func count(n *int64)string{if n==nil{return "—"};return group(strconv.FormatInt(*n,10))}
func group(s string)string{
	a,b,has:=strings.Cut(s,".");for i:=len(a)-3;i>0&&a[i-1]!='-';i-=3{a=a[:i]+","+a[i:]}
	if has{return a+"."+b};return a
}
func pct(n *float64)string{if n==nil{return "—"};return fmt.Sprintf("%+.2f%%",*n)}
func currentPrice(r Row)string{if !r.Current||r.Item.Listed==nil||!*r.Item.Listed{return "—"};return price(r.Item.Price)}
func currentCount(r Row)string{if !r.Current{return "—"};return count(r.Item.Listings)}
func currentPct(r Row)string{if !r.Current||r.Item.Listed==nil||!*r.Item.Listed{return "—"};return pct(r.Item.ChangePct)}
func currentBasis(r Row)string{if !r.Current||r.Item.Listed==nil||!*r.Item.Listed||r.Item.ChangeBasisSeconds==nil{return "—"};return fmt.Sprintf("%.0f分",float64(*r.Item.ChangeBasisSeconds)/60)}
func outcome(s string)string{switch s{case "new_snapshot":return "新規観測を保存";case "unchanged":return "同じ観測時刻";case "fetch_failed":return "取得失敗";case "attempting":return "収集中";case "regression":return "古い観測を拒否";case "analysis_failed":return "分析失敗";case "storage_failed":return "保存失敗";default:return "状態不明"}}
func classification(s string)string{switch s{case "thin_listing_risk":return "少数出品・価格不安定";case "ask_drop_watch":return "値下がり監視";case "ask_rise_watch":return "値上がり監視";default:return "その他"}}
func Build(root,out,ref string)error{
	p,e:=Load(root,ref);if e!=nil{return e}
	t,e:=template.New("page.html").Funcs(template.FuncMap{"jst":timeText,"pt":ptrTime,"iso":iso,"price":price,"count":count,"pct":pct,"ask":currentPrice,"listings":currentCount,"change":currentPct,"basis":currentBasis,"refAsk":func(s string)string{return s+" ギーナ"},"sameReport":func(a,b *AIReport)bool{return a!=nil&&b!=nil&&a.AnalyzedAt.Equal(b.AnalyzedAt)},"isoPtr":func(t *time.Time)string{if t==nil{return ""};return iso(*t)},"askNumber":func(v float64)string{return price(&v)},"outcome":outcome,"classify":classification}).ParseFS(assets,"page.html");if e!=nil{return e}
	if e=os.MkdirAll(out,0755);e!=nil{return e}
	render:=func(name string,v Page)error{
		f,e:=os.Create(filepath.Join(out,name));if e!=nil{return e}
		e=t.Execute(f,v);ce:=f.Close();if e!=nil{return e};return ce
	}
	for _,x:=range []struct{file,kind,title string}{{"index.html","home","市場ダッシュボード"},{"materials.html","materials","素材価格一覧"},{"analysis.html","archive","AI分析履歴"},{"guide.html","guide","読み方・分析基準"}}{
		v:=p;v.Kind=x.kind;v.Title=x.title;if e=render(x.file,v);e!=nil{return e}
	}
	items:=map[int64]Row{};for _,r:=range p.Rows{items[r.Item.Key]=r};for _,r:=range p.Focus{items[r.Item.Key]=r}
	for _,r:=range items{
		v:=p;v.Kind="item";v.Title=p.Name(r.Item.Key,r.Item.Name).Default();v.Item=&r
		if p.Reference!=nil{for i:=range p.Reference.Items{if p.Reference.Items[i].ItemID==r.Item.Key{v.ItemReference=&p.Reference.Items[i];break}}}
		if p.History!=nil{for _,h:=range p.History.Items{if h.Key==r.Item.Key{v.Windows=h.Windows;break}}}
		if e=render(r.Link(),v);e!=nil{return e}
	}
	for _,r:=range p.Reports{v:=p;v.Kind="article";v.Title=r.Label();v.Article=&r;if e=render(r.Slug(),v);e!=nil{return e}}
	for _,name:=range []string{"style.css","app.js"}{b,e:=assets.ReadFile(name);if e!=nil{return e};if e=os.WriteFile(filepath.Join(out,name),b,0644);e!=nil{return e}}
	// A small machine-readable deployment receipt; no external requests.
	b,e:=json.MarshalIndent(struct{Ref string `json:"source_commit"`; ObservedAt *time.Time `json:"observed_at"`; Reports int `json:"ai_reports"`}{ref,func()*time.Time{if p.Snapshot==nil{return nil};return &p.Snapshot.ObservedAt}(),len(p.Reports)},"","  ");if e!=nil{return e}
	return os.WriteFile(filepath.Join(out,"build.json"),append(b,'\n'),0644)
}
