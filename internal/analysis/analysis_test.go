package analysis

import "testing"
func TestTarget(t *testing.T){
	b:=int64(780000)
	s:=TargetSell(b)
	if 878*s<1100*b || 878*(s-1)>=1100*b{t.Fatalf("incorrect target %d",s)}
}
