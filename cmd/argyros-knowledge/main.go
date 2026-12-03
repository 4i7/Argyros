package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/4i7/Argyros/internal/knowledge"
)
func main(){
	root:=flag.String("data","data/asia-marchutan-asmodian","canonical data directory")
	out:=flag.String("out","knowledge/live","generated knowledge directory")
	check:=flag.Bool("check",false,"compare generated projections without writing")
	flag.Parse()
	if err:=knowledge.Generate(*root,*out,*check);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
