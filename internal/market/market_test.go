package market

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)
const sample = `{"total":1,"limit":1000,"offset":0,"window":"1h","items":[{"item_key":610610016,"name":"Radiant Odyle","price":780000,"listings":36,"captured_at":"2026-12-02T12:10:50Z","listed":true,"units_sold":null}]}`
func TestDecode(t *testing.T){
	now:=time.Date(2026,12,2,12,30,0,0,time.UTC)
	s,e:=Decode([]byte(sample),now)
	if e!=nil || len(s.Items)!=1 || s.Items[0].UnitsSold!=nil || s.ServerID!=12505{t.Fatalf("%+v %v",s,e)}
	for _,bad:=range []string{"no available server",sample+"{}",strings.Replace(sample,`"total":1`,`"total":2`,1),strings.Replace(sample,`"price":780000`,`"price":null`,1),strings.Replace(sample,"2026-12-02","2027-12-02",1)}{
		if _,e:=Decode([]byte(bad),now);e==nil{t.Errorf("accepted %s",bad)}
	}
}
func TestDecimalUnitPrice(t *testing.T) {
	now:=time.Date(2026,12,2,12,30,0,0,time.UTC)
	for _,price:=range []string{"146666.0","146666.25","146666"} {
		body:=strings.Replace(sample,"780000",price,1)
		body=strings.Replace(body,`"units_sold":null`,`"units_sold":20,"sold_avg_price":146667.5`,1)
		s,err:=Decode([]byte(body),now)
		if err!=nil{t.Fatal(err)}
		if *s.Items[0].SoldAvgPrice!=146667.5 || *s.Items[0].Price<146666 || *s.Items[0].Price>146666.25{t.Fatalf("%+v",s.Items[0])}
		if price=="146666.25" && *s.Items[0].Price!=146666.25{t.Fatal("fractional price lost")}
	}
}
func TestOneRequest(t *testing.T){
	n:=0
	s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){n++;w.Header().Set("Retry-After","7200");w.WriteHeader(429)}))
	defer s.Close()
	now:=time.Now()
	f,e:=Fetch(s.Client(),s.URL,func()time.Time{return now})
	if e==nil || n!=1 || f.StatusCode!=429 || !f.RetryAfter.Equal(now.Add(2*time.Hour)){t.Fatalf("%+v %v requests=%d",f,e,n)}
}
func TestRedirectNotFollowed(t *testing.T){
	n:=0
	s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){n++;http.Redirect(w,r,"/other",302)}))
	defer s.Close()
	f,e:=Fetch(s.Client(),s.URL,time.Now)
	if e==nil || n!=1 || f.StatusCode!=302{t.Fatalf("%+v %v requests=%d",f,e,n)}
}

func TestIsolateInvalidRowsAndNullableListingFlag(t *testing.T){
	now:=time.Date(2026,12,2,12,30,0,0,time.UTC)
	body:=`{"total":6,"limit":1000,"offset":0,"window":"1h","items":[
	{"item_key":610610016,"name":"Radiant Odyle","price":780000,"listings":36,"captured_at":"2026-12-02T12:10:50Z"},
	{"item_key":602460007,"name":"Unlisted","listed":null,"price":null,"listings":null,"captured_at":null},
	{"item_key":1,"name":"Conflict","price":100,"listings":1,"captured_at":"2026-12-02T12:10:50Z","listed":true},
	{"item_key":1,"name":"Duplicate","price":"bad"},
	{"item_key":2,"name":"","price":99},
	{"item_key":3,"name":"Unknown","price":50,"captured_at":"2026-12-02T12:20:00Z"}]}`
	s,e:=Decode([]byte(body),now);if e!=nil{t.Fatal(e)}
	if s.Coverage==nil||s.Coverage.SourceRows!=6||s.Coverage.AcceptedRows!=3||len(s.Coverage.Rejected)!=3||s.Coverage.DerivedListedRows!=1||s.Coverage.UnknownListedRows!=2{t.Fatalf("%+v",s.Coverage)}
	if s.ObservedAt.Format(time.RFC3339)!="2026-12-02T12:10:50Z"{t.Fatal("unknown row advanced market time")}
	if s.Items[2].Listed==nil||!*s.Items[2].Listed||s.Items[2].ListedBasis!="observed_listing_count"{t.Fatal("valid ask lost")}
	if s.Items[1].Listed!=nil{t.Fatal("missing listing state invented")}
	for _,r:=range s.Coverage.Rejected{if r.Key==1&&r.Reason!="duplicate_item_key"{t.Fatal("duplicate not quarantined")}}
}
