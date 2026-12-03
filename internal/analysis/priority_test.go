package analysis
import "testing"
func TestPriority(t *testing.T){
 a,b,c:=99.0,-12.0,20.0
 s:=[]Signal{{ItemKey:1,Classification:"thin_listing_risk",ChangePct:&a},{ItemKey:2,Classification:"ask_drop_watch",ChangePct:&b},{ItemKey:3,Classification:"ask_rise_watch",ChangePct:&c}}
 SortSignals(s);if s[0].ItemKey!=3||s[1].ItemKey!=2||s[2].ItemKey!=1{t.Fatal(s)}
}
