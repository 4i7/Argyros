// Package store maintains immutable observations and a separate attempt ledger.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/4i7/Argyros/internal/market"
)

type Status struct {
	Schema int `json:"schema_version"`
	Source string `json:"source"`
	AttemptedAt time.Time `json:"attempted_at"`
	CompletedAt time.Time `json:"completed_at"`
	NextAllowedAt time.Time `json:"next_allowed_at"`
	Outcome string `json:"outcome"`
	HTTPStatus int `json:"http_status,omitempty"`
	ConsecutiveFailures int `json:"consecutive_failures"`
	Error string `json:"error,omitempty"`
	LatestObservedAt *time.Time `json:"latest_observed_at"`
}

func Read[T any](path string) (T,error) {
	var v T
	b,e:=os.ReadFile(path)
	if e!=nil{return v,e}
	e=json.Unmarshal(b,&v)
	return v,e
}
func Write(path string, v any) error {
	b,e:=json.MarshalIndent(v,"","  ")
	if e!=nil{return e}
	if e=os.MkdirAll(filepath.Dir(path),0755);e!=nil{return e}
	f,e:=os.CreateTemp(filepath.Dir(path),".argyros-*")
	if e!=nil{return e}
	defer os.Remove(f.Name())
	if _,e=f.Write(append(b,'\n'));e!=nil{f.Close();return e}
	if e=f.Close();e!=nil{return e}
	if e=os.Chmod(f.Name(),0644);e!=nil{return e}
	return os.Rename(f.Name(),path)
}
func Latest(root string)(market.Snapshot,error){return Read[market.Snapshot](filepath.Join(root,"latest.json"))}
func LastStatus(root string)(Status,error){return Read[Status](filepath.Join(root,"status.json"))}
func SaveStatus(root string,s Status)error{return Write(filepath.Join(root,"status.json"),s)}
func CanAttempt(s Status, now time.Time) bool {
	return !now.Before(s.NextAllowedAt) && (s.AttemptedAt.IsZero() || !now.Before(s.AttemptedAt.Add(time.Hour)))
}

// Save rejects time regressions and leaves identical observation times immutable.
func Save(root string,s market.Snapshot)(string,error){
	old,e:=Latest(root)
	if e!=nil && !errors.Is(e,os.ErrNotExist){return "",e}
	if e==nil {
		if old.ServerID!=s.ServerID || old.Source!=s.Source{return "",fmt.Errorf("market identity mismatch")}
		if s.ObservedAt.Before(old.ObservedAt){return "regression",nil}
		if s.ObservedAt.Equal(old.ObservedAt){return "unchanged",nil}
	}
	t:=s.ObservedAt.UTC()
	p:=filepath.Join(root,"history",t.Format("2006-01-02"),t.Format("150405.000000000")+".json")
	if prior,err:=Read[market.Snapshot](p);err==nil{
		if !prior.ObservedAt.Equal(t) || prior.ServerID!=s.ServerID || prior.Source!=s.Source{return "",fmt.Errorf("history identity mismatch")}
		s=prior // Recover after interrupted latest write without overwriting history.
	}else if !errors.Is(err,os.ErrNotExist){return "",err
	}else if err=Write(p,s);err!=nil{return "",err}
	if e=Write(filepath.Join(root,"latest.json"),s);e!=nil{return "",e}
	return "new_snapshot",nil
}
