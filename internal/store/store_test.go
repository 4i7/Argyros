package store

import (
	"testing"
	"time"
	"github.com/4i7/Argyros/internal/market"
)
func TestMonotonic(t *testing.T){
	root:=t.TempDir()
	now:=time.Now().UTC()
	s:=market.Snapshot{ServerID:12505,Source:market.Source,ObservedAt:now}
	for _,want:=range []string{"new_snapshot","unchanged"}{
		got,e:=Save(root,s);if e!=nil||got!=want{t.Fatalf("%s %v",got,e)}
	}
	s.ObservedAt=now.Add(-time.Hour)
	got,e:=Save(root,s);if e!=nil||got!="regression"{t.Fatalf("%s %v",got,e)}
	old,e:=Latest(root);if e!=nil||!old.ObservedAt.Equal(now){t.Fatalf("%+v %v",old,e)}
}
func TestInterval(t *testing.T){
	now:=time.Now()
	s:=Status{AttemptedAt:now,NextAllowedAt:now.Add(2*time.Hour)}
	if CanAttempt(s,now.Add(time.Hour))||!CanAttempt(s,now.Add(2*time.Hour)){t.Fatal("backoff not enforced")}
}
