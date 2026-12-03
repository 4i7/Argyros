package site

import (
 "fmt"
 "path/filepath"
 "os"
 "errors"
 "strings"
 "sort"
 "regexp"
 "github.com/4i7/Argyros/internal/store"
)
type ItemName struct {
 ID int64 `json:"item_id"`
 EN string `json:"en"`
 JA string `json:"ja"`
 Source string `json:"source"`
 Verification string `json:"verification"`
}
type NameCatalog struct {
 Schema int `json:"schema_version"`
 Scope string `json:"scope"`
 Items []ItemName `json:"items"`
}
func loadNames(root string)(map[int64]ItemName,error){
 c,e:=store.Read[NameCatalog](filepath.Join(root,"data","localization","items.json"))
 if errors.Is(e,os.ErrNotExist){return map[int64]ItemName{},nil};if e!=nil{return nil,e}
 if c.Schema!=1{return nil,fmt.Errorf("invalid name catalog schema")}
 m:=map[int64]ItemName{}
 for _,x:=range c.Items{
  if x.ID<=0||strings.TrimSpace(x.EN)==""||m[x.ID].ID!=0{return nil,fmt.Errorf("invalid name identity %d",x.ID)}
  if x.JA!=""&&(x.Verification!="third_party_client_data"||!validNameSource(x)){return nil,fmt.Errorf("unverified localization %d",x.ID)}
  if x.JA==""&&(x.Source!=""||x.Verification!="unverified"){return nil,fmt.Errorf("invalid missing localization %d",x.ID)}
  m[x.ID]=x
 }
 return m,nil
}
func (p Page) Name(id int64,fallback string)ItemName{
 n,ok:=p.Names[id];if ok{return n}
 if fallback==""{fallback=fmt.Sprintf("Item %d",id)}
 return ItemName{ID:id,EN:fallback,Verification:"unverified"}
}
func(n ItemName) Default()string{if n.JA!=""{return n.JA};return n.EN}
func(n ItemName) Missing()bool{return n.JA==""}
func(p Page) NameCount()int{n:=0;for _,r:=range p.Rows{if p.Name(r.Item.Key,r.Item.Name).JA!=""{n++}};return n}
// Localize only exact catalog labels in historical prose, longest first, in a
// single pass. Original report JSON is never rewritten. The browser receives
// both safe text variants. Unknown or ambiguous labels remain untouched.
func(p Page) Text(s,lang string)string{
 pairs:=map[string]string{};conflicts:=map[string]bool{}
 for _,n:=range p.Names{
  if n.JA==""{continue}
  from,to:=n.EN,n.JA;if lang=="en"{from,to=to,from}
  if from==to{continue}
  if old,ok:=pairs[from];ok&&old!=to{conflicts[from]=true};pairs[from]=to
 }
 keys:=[]string{};for k:=range pairs{if !conflicts[k]{keys=append(keys,k)}}
 if len(keys)==0{return s}
 sort.Slice(keys,func(i,j int)bool{if len(keys[i])!=len(keys[j]){return len(keys[i])>len(keys[j])};return keys[i]<keys[j]})
 // Protect ASCII word boundaries, so e.g. Odyle never changes inside
 // an unrelated English identifier. Japanese label matches are exact strings.
 patterns:=make([]string,len(keys));for i,k:=range keys{patterns[i]=regexp.QuoteMeta(k)}
 re:=regexp.MustCompile(`https?://[^\s<>]+|`+strings.Join(patterns,"|"))
 isWord:=func(b byte)bool{return b>='a'&&b<='z'||b>='A'&&b<='Z'||b>='0'&&b<='9'||b=='_'}
 var out strings.Builder;end:=0
 for _,loc:=range re.FindAllStringIndex(s,-1){
  a,b:=loc[0],loc[1];match:=s[a:b];out.WriteString(s[end:a])
  if strings.HasPrefix(match,"http://")||strings.HasPrefix(match,"https://")||(lang=="ja"&&((a>0&&isWord(s[a-1]))||(b<len(s)&&isWord(s[b])))){out.WriteString(match)}else{out.WriteString(pairs[match])};end=b
 }
 out.WriteString(s[end:]);return out.String()
}

func validNameSource(n ItemName)bool{
 for _,s:=range []string{"https://aion2pedia.com/ja/db/item/%d/","https://dbaion2.ru/ja/items/%d/","https://aion2.gaming.tools/ja/items/%d"}{
  if n.Source==fmt.Sprintf(s,n.ID){return true}
 }
 return false
}
