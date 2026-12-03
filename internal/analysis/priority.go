package analysis
import (
 "math"
 "sort"
)
// Put actionable observation changes ahead of thin-book warnings, then sort
// by absolute change, with a stable ID tie break. No signal is a trade.
func SortSignals(s []Signal){
 sort.SliceStable(s,func(i,j int)bool{
  a,b:=s[i],s[j]
  ar,br:=a.Classification=="thin_listing_risk",b.Classification=="thin_listing_risk"
  if ar!=br{return !ar}
  av,bv:=0.0,0.0
  if a.ChangePct!=nil{av=math.Abs(*a.ChangePct)};if b.ChangePct!=nil{bv=math.Abs(*b.ChangePct)}
  if av!=bv{return av>bv};return a.ItemKey<b.ItemKey
 })
}
