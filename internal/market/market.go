// Package market models public asking-price observations, not completed trades.
package market

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const Source = "https://aion2.exchange/api/items?server=12505&section=materials&limit=1000&window=1h"
const MaxAge = time.Hour
const MaxBody = 8 << 20

type Item struct {
	Key int64 `json:"item_key"`
	Name string `json:"name"`
	Price *float64 `json:"price"`
	Listings *int64 `json:"listings"`
	CapturedAt *time.Time `json:"captured_at"`
	Listed *bool `json:"listed"`
	ChangePct *float64 `json:"change_pct"`
	ChangeBasisSeconds *int64 `json:"change_basis_seconds"`
	UnitsSold *int64 `json:"units_sold"`
	SoldAvgPrice *float64 `json:"sold_avg_price"`
	StatsFetchedAt *time.Time `json:"stats_fetched_at"`
}

type page struct {
	Total int `json:"total"`
	Limit int `json:"limit"`
	Offset int `json:"offset"`
	Window string `json:"window"`
	Items []Item `json:"items"`
}

type Snapshot struct {
	Schema int `json:"schema_version"`
	Source string `json:"source"`
	ServerID int `json:"server_id"`
	Region string `json:"region"`
	Faction string `json:"faction"`
	Server string `json:"server"`
	Currency string `json:"currency"`
	ObservedAt time.Time `json:"observed_at"`
	FetchedAt time.Time `json:"fetched_at"`
	Items []Item `json:"items"`
}

func Decode(body []byte, now time.Time) (Snapshot, error) {
	var p page
	d := json.NewDecoder(bytes.NewReader(body))
	if err := d.Decode(&p); err != nil { return Snapshot{}, fmt.Errorf("invalid API JSON: %w",err) }
	var extra any
	if d.Decode(&extra) != io.EOF { return Snapshot{}, fmt.Errorf("trailing response data") }
	if p.Total <= 0 || p.Total != len(p.Items) || p.Offset != 0 || p.Limit < p.Total || p.Window != "1h" {
		return Snapshot{}, fmt.Errorf("empty, partial or unexpected page: total=%d rows=%d offset=%d window=%q",p.Total,len(p.Items),p.Offset,p.Window)
	}
	seen := make(map[int64]bool)
	var latest time.Time
	for i := range p.Items {
		x := &p.Items[i]
		if x.Key <= 0 || strings.TrimSpace(x.Name)=="" || seen[x.Key] || x.Listed == nil {
			return Snapshot{},fmt.Errorf("invalid or duplicate item identity: %d",x.Key)
		}
		seen[x.Key]=true
		if x.CapturedAt != nil {
			if x.CapturedAt.IsZero() || x.CapturedAt.After(now.Add(2*time.Minute)) { return Snapshot{},fmt.Errorf("invalid capture time for %d",x.Key) }
			u:=x.CapturedAt.UTC(); x.CapturedAt=&u
			if u.After(latest) { latest=u }
		}
		if x.Listings != nil && *x.Listings < 0 { return Snapshot{},fmt.Errorf("negative listings for %d",x.Key) }
		if *x.Listed && (x.Price==nil || *x.Price<=0 || x.Listings==nil || *x.Listings<=0 || x.CapturedAt==nil) { return Snapshot{},fmt.Errorf("listed item lacks valid ask: %d",x.Key) }
	}
	if latest.IsZero() { return Snapshot{},fmt.Errorf("no observed timestamps") }
	sort.Slice(p.Items,func(i,j int) bool {return p.Items[i].Key<p.Items[j].Key})
	return Snapshot{1,Source,12505,"AS","Asmodian","Marchutan","Kinah",latest,now.UTC(),p.Items},nil
}

type FetchResult struct {
	Snapshot Snapshot
	StatusCode int
	RetryAfter time.Time
}

// Fetch makes one explicit HTTP request. Redirects and application retries are disabled.
func Fetch(client *http.Client, endpoint string, now func() time.Time) (FetchResult,error) {
	c := *client
	c.CheckRedirect = func(*http.Request,[]*http.Request) error {return http.ErrUseLastResponse}
	req,err:=http.NewRequest(http.MethodGet,endpoint,nil)
	if err!=nil{return FetchResult{},err}
	req.Header.Set("Accept","application/json")
	req.Header.Set("User-Agent","Argyros/0.1 (+https://github.com/4i7/Argyros)")
	resp,err:=c.Do(req)
	if err!=nil{return FetchResult{},fmt.Errorf("request failed: %w",err)}
	defer resp.Body.Close()
	r:=FetchResult{StatusCode:resp.StatusCode,RetryAfter:retryAfter(resp.Header.Get("Retry-After"),now())}
	if resp.StatusCode!=http.StatusOK{return r,fmt.Errorf("HTTP %d",resp.StatusCode)}
	body,err:=io.ReadAll(io.LimitReader(resp.Body,MaxBody+1))
	if err!=nil{return r,fmt.Errorf("response read: %w",err)}
	if len(body)>MaxBody{return r,fmt.Errorf("response exceeds size limit")}
	r.Snapshot,err=Decode(body,now())
	return r,err
}

func retryAfter(s string, now time.Time) time.Time {
	if n,e:=strconv.ParseInt(s,10,32);e==nil && n>=0 {return now.Add(time.Duration(n)*time.Second)}
	if t,e:=http.ParseTime(s);e==nil{return t}
	return time.Time{}
}
