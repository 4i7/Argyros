package main

import (
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/4i7/Argyros/internal/analysis"
	"github.com/4i7/Argyros/internal/market"
	"github.com/4i7/Argyros/internal/store"
)

func run(root string,now func() time.Time,client *http.Client,endpoint string)error{
	start:=now().UTC()
	prior,e:=store.LastStatus(root)
	if e!=nil && !errors.Is(e,os.ErrNotExist){return e}
	if !store.CanAttempt(prior,start){fmt.Println("skipped: request interval or Retry-After");return nil}
	status:=store.Status{Schema:1,Source:market.Source,AttemptedAt:start,NextAllowedAt:start.Add(time.Hour),Outcome:"attempting"}
	old,e:=store.Latest(root)
	if e==nil{status.LatestObservedAt=&old.ObservedAt}else if !errors.Is(e,os.ErrNotExist){return e}
	if e=store.SaveStatus(root,status);e!=nil{return e}
	f,fetchErr:=market.Fetch(client,endpoint,now)
	status.CompletedAt=now().UTC()
	status.HTTPStatus=f.StatusCode
	if f.RetryAfter.After(status.NextAllowedAt){status.NextAllowedAt=f.RetryAfter.UTC()}
	if fetchErr!=nil{
		status.Outcome="fetch_failed"
		status.Error=fetchErr.Error()
	}else{
		status.Outcome,e=store.Save(root,f.Snapshot)
		if e!=nil{status.Outcome="storage_failed";status.Error=e.Error()
		}else if status.Outcome=="new_snapshot" || status.Outcome=="unchanged"{
			s,readErr:=store.Latest(root)
			if readErr!=nil{return readErr}
			status.LatestObservedAt=&s.ObservedAt
			if e=store.Write(filepath.Join(root,"report.json"),analysis.Build(s,now()));e!=nil{status.Outcome="analysis_failed";status.Error=e.Error()}
		}
	}
	if e=store.SaveStatus(root,status);e!=nil{return e}
	fmt.Printf("outcome=%s http=%d latest=%v\n",status.Outcome,status.HTTPStatus,status.LatestObservedAt)
	if status.Error!=""{return errors.New(status.Error)}
	if status.Outcome=="regression"{return errors.New("upstream observation regressed")}
	return nil
}
func main(){
	root:=flag.String("data","data/asia-marchutan-asmodian","observation directory")
	flag.Parse()
	if e:=run(*root,time.Now,&http.Client{Timeout:30*time.Second},market.Source);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
}
