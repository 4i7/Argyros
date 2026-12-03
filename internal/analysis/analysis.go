// Package analysis produces reproducible screening signals, never execution claims.
package analysis

import (
	"math"
	"sort"
	"time"

	"github.com/4i7/Argyros/internal/market"
)
type Signal struct {
	ItemKey int64 `json:"item_key"`
	Name string `json:"name"`
	Ask float64 `json:"ask"`
	Listings int64 `json:"listings"`
	ChangePct *float64 `json:"change_pct"`
	ChangeBasisSeconds *int64 `json:"change_basis_seconds"`
	ObservedAt time.Time `json:"observed_at"`
	Classification string `json:"classification"`
	// Conservative illustrative target, not an observed sale or prediction.
	TargetSellROI10 int64 `json:"target_sell_roi10_assuming_2pct_registration"`
}
type Report struct {
	Schema int `json:"schema_version"`
	Source string `json:"source"`
	ServerID int `json:"server_id"`
	ObservedAt time.Time `json:"observed_at"`
	GeneratedAt time.Time `json:"generated_at"`
	Freshness string `json:"freshness"`
	Total int `json:"total"`
	Coverage *market.Coverage `json:"coverage,omitempty"`
	Listed int `json:"listed"`
	CurrentRows int `json:"current_rows"`
	SalesStatsRows int `json:"sales_stats_rows"`
	Signals []Signal `json:"signals"`
	Limitations []string `json:"limitations"`
}

// ROI=(0.88*S-B)/(B+0.02*S)>=0.10 implies S>=1.1*B/0.878.
// Use integer arithmetic; game-specific rounding and caps remain unknown.
func TargetSell(b float64) int64 {
	if math.IsNaN(b) || math.IsInf(b,0) || b<=0 || b>8_000_000_000_000_000{return 0}
	// Round fractional unit acquisition cost up before computing the target.
	cost:=int64(math.Ceil(b))
	return (1100*cost+877)/878
}
func Build(s market.Snapshot,now time.Time)Report{
	r:=Report{Schema:1,Source:s.Source,ServerID:s.ServerID,ObservedAt:s.ObservedAt,GeneratedAt:now.UTC(),Freshness:"fresh",Total:len(s.Items),Signals:[]Signal{},Limitations:[]string{"Asks, not transactions; listings are not units.","World market, depth, tradeability and recipe inputs not verified.","Registration fee of 2% is an assumption; target is not a trading recommendation.","No personal inventory or automated orders."}}
	r.Coverage=s.Coverage
	if s.Coverage!=nil&&(len(s.Coverage.Rejected)>0||s.Coverage.UnknownListedRows>0){
		r.Limitations=append(r.Limitations,"Some source rows were rejected or have unknown listing state; do not treat the accepted subset as complete market coverage.")
	}
	age:=now.Sub(s.ObservedAt)
	if age>3*time.Hour{r.Freshness="expired"}else if age>market.MaxAge{r.Freshness="reference_only"}
	for _,x:=range s.Items{
		if x.UnitsSold!=nil && x.StatsFetchedAt!=nil{r.SalesStatsRows++}
		if x.Listed==nil || !*x.Listed {continue}
		r.Listed++
		if x.CapturedAt==nil || !x.CapturedAt.Equal(s.ObservedAt) || x.Price==nil || x.Listings==nil {continue}
		r.CurrentRows++
		kind:=""
		if *x.Listings<5 {kind="thin_listing_risk"
		}else if x.ChangePct!=nil && x.ChangeBasisSeconds!=nil && *x.ChangeBasisSeconds>=2700 && *x.ChangeBasisSeconds<=4500 {
			if *x.ChangePct<=-8 {kind="ask_drop_watch"}else if *x.ChangePct>=8 {kind="ask_rise_watch"}
		}
		if kind!=""{r.Signals=append(r.Signals,Signal{x.Key,x.Name,*x.Price,*x.Listings,x.ChangePct,x.ChangeBasisSeconds,*x.CapturedAt,kind,TargetSell(*x.Price)})}
	}
	sort.Slice(r.Signals,func(i,j int)bool{return r.Signals[i].ItemKey<r.Signals[j].ItemKey})
	return r
}
