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
	ListedBasis string `json:"listed_basis,omitempty"`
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
	Items []json.RawMessage `json:"items"`
}

type RejectedRow struct {
	Index int `json:"index"`
	Key int64 `json:"item_key,omitempty"`
	Reason string `json:"reason"`
}
type Coverage struct {
	SourceRows int `json:"source_rows"`
	AcceptedRows int `json:"accepted_rows"`
	Rejected []RejectedRow `json:"rejected_rows"`
	DerivedListedRows int `json:"derived_listed_rows"`
	UnknownListedRows int `json:"unknown_listed_rows"`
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
	Coverage *Coverage `json:"coverage,omitempty"`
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
	// Decode identity separately, so even a malformed duplicate cannot silently
	// make the other row authoritative. Reject duplicate IDs as a group.
	keys:=make([]int64,len(p.Items))
	counts:=make(map[int64]int)
	for i,raw:=range p.Items{
		var identity struct{Key int64 `json:"item_key"`}
		if json.Unmarshal(raw,&identity)==nil&&identity.Key>0{keys[i]=identity.Key;counts[identity.Key]++}
	}
	coverage:=&Coverage{SourceRows:len(p.Items),Rejected:[]RejectedRow{}}
	items:=make([]Item,0,len(p.Items))
	var latest time.Time
	for i,raw:=range p.Items{
		var x Item
		reason:=""
		if keys[i]<=0{reason="missing_or_invalid_item_key"
		}else if counts[keys[i]]>1{reason="duplicate_item_key"
		}else if json.Unmarshal(raw,&x)!=nil{reason="invalid_row_field_type"
		}else if strings.TrimSpace(x.Name)==""{reason="missing_item_name"
		}else if x.CapturedAt!=nil&&(x.CapturedAt.IsZero()||x.CapturedAt.After(now.Add(2*time.Minute))){reason="invalid_capture_time"
		}else if x.Listings!=nil&&*x.Listings<0{reason="negative_listing_count"
		}else if x.Price!=nil&&*x.Price<0{reason="negative_ask"
		}
		if reason==""{
			// A nullable/missing listed flag is not an identity error. The
			// observed listing count can establish listing presence, but only
			// when an actual capture time exists. Never infer from price alone.
			x.ListedBasis=""
			if x.Listed!=nil{x.ListedBasis="source_flag"
			}else if x.Listings!=nil&&x.CapturedAt!=nil{
				listed:=*x.Listings>0;x.Listed=&listed;x.ListedBasis="observed_listing_count"
			}
			if x.Listed!=nil&&x.Listings!=nil&&*x.Listed!=(*x.Listings>0){reason="inconsistent_listing_state"
			}else if x.Listed!=nil&&*x.Listed&&(x.Price==nil||*x.Price<=0||x.Listings==nil||*x.Listings<=0||x.CapturedAt==nil){reason="listed_without_valid_observation"}
		}
		if reason!=""{coverage.Rejected=append(coverage.Rejected,RejectedRow{i,keys[i],reason});continue}
		if x.ListedBasis=="observed_listing_count"{coverage.DerivedListedRows++}
		if x.Listed==nil{coverage.UnknownListedRows++}
		if x.CapturedAt!=nil{
			u:=x.CapturedAt.UTC();x.CapturedAt=&u
			// An unknown listing state cannot advance the actionable market clock.
			if x.Listed!=nil&&u.After(latest){latest=u}
		}
		items=append(items,x)
	}
	coverage.AcceptedRows=len(items)
	if latest.IsZero(){
		// Only bounded structural diagnostics; never log the upstream body.
		first:="none"
		if len(coverage.Rejected)>0{r:=coverage.Rejected[0];first=fmt.Sprintf("%d:%s",r.Key,r.Reason)}
		return Snapshot{},fmt.Errorf("no valid observed rows: source=%d accepted=%d rejected=%d unknown_listing_state=%d first_rejection=%s",coverage.SourceRows,coverage.AcceptedRows,len(coverage.Rejected),coverage.UnknownListedRows,first)
	}
	sort.Slice(items,func(i,j int) bool {return items[i].Key<items[j].Key})
	return Snapshot{Schema:1,Source:Source,ServerID:12505,Region:"AS",Faction:"Asmodian",Server:"Marchutan",Currency:"Kinah",ObservedAt:latest,FetchedAt:now.UTC(),Items:items,Coverage:coverage},nil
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
