package analysis

import (
	"testing"
	"time"
)
func TestHistoryWindow(t *testing.T){
	end:=time.Date(2026,12,2,12,10,0,0,time.UTC)
	p:=[]Point{{end,300,5},{end.Add(-time.Hour),100,9},{end.Add(-2*time.Hour),500,20}}
	w:=Summarize(p,end,"1h",time.Hour)
	if w.Samples!=2 || *w.Median!=200 || *w.Min!=100 || *w.Max!=300 || *w.ChangePct!=200 || *w.FirstListings!=9 || *w.LastListings!=5{t.Fatalf("%+v",w)}
	w=Summarize(nil,end,"1h",time.Hour)
	if w.Samples!=0 || w.Median!=nil || w.ChangePct!=nil{t.Fatalf("%+v",w)}
}

func TestFractionalHistory(t *testing.T){
	end:=time.Now()
	w:=Summarize([]Point{{end,146666.25,5}},end,"1h",time.Hour)
	if w.Min==nil || *w.Min!=146666.25 || *w.Median!=146666.25{t.Fatalf("%+v",w)}
}
