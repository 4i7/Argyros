package site
import (
 "testing"
 "strings"
 "path/filepath"
 "github.com/4i7/Argyros/internal/store"
)
func TestNames(t *testing.T){
 root:=t.TempDir()
 c:=NameCatalog{Schema:1,Items:[]ItemName{{610610013,"Odyle","オード","https://aion2pedia.com/ja/db/item/610610013/","third_party_client_data"},{610610016,"Radiant Odyle","煌めくオード","https://aion2pedia.com/ja/db/item/610610016/","third_party_client_data"},{99,"Unknown","","","unverified"}}}
 if e:=store.Write(filepath.Join(root,"data","localization","items.json"),c);e!=nil{t.Fatal(e)}
 m,e:=loadNames(root);if e!=nil{t.Fatal(e)}
 p:=Page{Names:m}
 if p.Name(99,"").Default()!="Unknown"||!p.Name(99,"").Missing(){t.Fatal("unknown name fabricated")}
 if got:=p.Text("Radiant Odyle / Odyle / OdyleX","ja");got!="煌めくオード / オード / OdyleX"{t.Fatal(got)}
 if got:=p.Text("煌めくオード / オード","en");got!="Radiant Odyle / Odyle"{t.Fatal(got)}
 if got:=p.Text("https://example.com/Odyle Radiant Odyle","ja");got!="https://example.com/Odyle 煌めくオード"{t.Fatal(got)}
 c.Items[0].Source="https://invalid.example/";if e=store.Write(filepath.Join(root,"data","localization","items.json"),c);e!=nil{t.Fatal(e)}
 if _,e=loadNames(root);e==nil||!strings.Contains(e.Error(),"unverified"){t.Fatal("accepted unverified label")}
}
