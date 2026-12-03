// argyros-due checks the existing durable guard without contacting the source.
package main
import (
 "errors"
 "fmt"
 "os"
 "time"
 "github.com/4i7/Argyros/internal/store"
)
func main(){
 s,e:=store.LastStatus("data/asia-marchutan-asmodian")
 if e!=nil&&!errors.Is(e,os.ErrNotExist){fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 if store.CanAttempt(s,time.Now()){fmt.Println("true")}else{fmt.Println("false")}
}
