package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/4i7/Argyros/internal/store"
)
func TestFailedAttemptPersistsBackoff(t *testing.T){
	n:=0
	s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){n++;w.WriteHeader(503)}))
	defer s.Close()
	now:=time.Now().UTC()
	root:=t.TempDir()
	if e:=run(root,func()time.Time{return now},s.Client(),s.URL);e==nil{t.Fatal("expected failed fetch")}
	if e:=run(root,func()time.Time{return now.Add(time.Minute)},s.Client(),s.URL);e!=nil{t.Fatal(e)}
	status,e:=store.LastStatus(root)
	if e!=nil||n!=1||status.Outcome!="fetch_failed"||status.HTTPStatus!=503{t.Fatalf("%+v %v requests=%d",status,e,n)}
}
