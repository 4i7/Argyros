package analysis

import "testing"
func TestTarget(t *testing.T){
	b:=int64(780000)
	s:=TargetSell(float64(b))
	if 878*s<1100*b || 878*(s-1)>=1100*b{t.Fatalf("incorrect target %d",s)}
}

func TestFractionalTarget(t *testing.T){
	if got,want:=TargetSell(146666.25),TargetSell(146667);got!=want{t.Fatalf("got %d want %d",got,want)}
}
