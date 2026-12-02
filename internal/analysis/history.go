package analysis

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/4i7/Argyros/internal/market"
	"github.com/4i7/Argyros/internal/store"
)

type Point struct {
	At time.Time
	Ask int64
	Listings int64
}

type Window struct {
	Duration string `json:"window"`
	Samples int `json:"samples"`
	FirstAt *time.Time `json:"first_at"`
	LastAt *time.Time `json:"last_at"`
	Min *int64 `json:"min"`
	P25 *int64 `json:"p25"`
	Median *float64 `json:"median"`
	P75 *int64 `json:"p75"`
	Max *int64 `json:"max"`
	FirstAsk *int64 `json:"first_ask"`
	LastAsk *int64 `json:"last_ask"`
	ChangePct *float64 `json:"change_pct"`
	FirstListings *int64 `json:"first_listings"`
	LastListings *int64 `json:"last_listings"`
}

type ItemHistory struct {
	Key int64 `json:"item_key"`
	Name string `json:"name"`
	Windows []Window `json:"windows"`
}

type HistoryReport struct {
	Schema int `json:"schema_version"`
	Source string `json:"source"`
	ServerID int `json:"server_id"`
	ObservedAt time.Time `json:"observed_at"`
	ArchiveSnapshots int `json:"archive_snapshots_28d"`
	Items []ItemHistory `json:"items"`
}

var windows = []struct {
	label string
	duration time.Duration
}{
	{"1h", time.Hour}, {"6h", 6*time.Hour}, {"24h", 24*time.Hour},
	{"3d", 72*time.Hour}, {"7d", 168*time.Hour}, {"14d", 336*time.Hour}, {"28d", 672*time.Hour},
}

// Summarize uses actual capture times and observed asks only. Empty windows
// retain null statistics. Quartiles use nearest-rank; median averages middle values.
func Summarize(points []Point, end time.Time, label string, duration time.Duration) Window {
	w := Window{Duration: label}
	var selected []Point
	for _, p := range points {
		if !p.At.Before(end.Add(-duration)) && !p.At.After(end) {
			selected = append(selected,p)
		}
	}
	w.Samples = len(selected)
	if w.Samples == 0 { return w }
	sort.Slice(selected,func(i,j int)bool{return selected[i].At.Before(selected[j].At)})
	first,last := selected[0],selected[len(selected)-1]
	w.FirstAt,w.LastAt=&first.At,&last.At
	w.FirstAsk,w.LastAsk=&first.Ask,&last.Ask
	w.FirstListings,w.LastListings=&first.Listings,&last.Listings
	if w.Samples>=2 && first.Ask>0 {
		change := (float64(last.Ask)/float64(first.Ask)-1)*100
		w.ChangePct=&change
	}
	prices:=make([]int64,0,w.Samples)
	for _,p:=range selected{prices=append(prices,p.Ask)}
	sort.Slice(prices,func(i,j int)bool{return prices[i]<prices[j]})
	n:=len(prices)
	w.Min,w.P25,w.P75,w.Max=&prices[0],&prices[(n+3)/4-1],&prices[(3*n+3)/4-1],&prices[n-1]
	median:=float64(prices[n/2])
	if n%2==0 {median=(float64(prices[n/2-1])+median)/2}
	w.Median=&median
	return w
}

func BuildHistory(root string, latest market.Snapshot)(HistoryReport,error){
	r:=HistoryReport{Schema:1,Source:latest.Source,ServerID:latest.ServerID,ObservedAt:latest.ObservedAt,Items:[]ItemHistory{}}
	end:=latest.ObservedAt.UTC()
	start:=end.Add(-28*24*time.Hour)
	points:=map[int64][]Point{}
	names:=map[int64]string{}
	seen:=map[int64]map[time.Time]bool{}
	for day:=start.Truncate(24*time.Hour);!day.After(end);day=day.Add(24*time.Hour){
		dir:=filepath.Join(root,"history",day.Format("2006-01-02"))
		entries,err:=os.ReadDir(dir)
		if os.IsNotExist(err){continue}
		if err!=nil{return r,err}
		for _,entry:=range entries{
			if entry.IsDir() || filepath.Ext(entry.Name())!=".json"{continue}
			s,err:=store.Read[market.Snapshot](filepath.Join(dir,entry.Name()))
			if err!=nil{return r,err}
			if s.Source!=latest.Source || s.ServerID!=latest.ServerID{return r,fmt.Errorf("history market identity mismatch")}
			if s.ObservedAt.Before(start) || s.ObservedAt.After(end){continue}
			r.ArchiveSnapshots++
			for _,x:=range s.Items{
				names[x.Key]=x.Name
				if x.Listed==nil || !*x.Listed || x.Price==nil || x.Listings==nil || x.CapturedAt==nil || !x.CapturedAt.Equal(s.ObservedAt){continue}
				at:=x.CapturedAt.UTC()
				if seen[x.Key]==nil{seen[x.Key]=map[time.Time]bool{}}
				if seen[x.Key][at]{continue}
				seen[x.Key][at]=true
				points[x.Key]=append(points[x.Key],Point{at,*x.Price,*x.Listings})
			}
		}
	}
	for key,name:=range names{
		item:=ItemHistory{Key:key,Name:name,Windows:[]Window{}}
		for _,window:=range windows{
			item.Windows=append(item.Windows,Summarize(points[key],end,window.label,window.duration))
		}
		r.Items=append(r.Items,item)
	}
	sort.Slice(r.Items,func(i,j int)bool{return r.Items[i].Key<r.Items[j].Key})
	return r,nil
}
