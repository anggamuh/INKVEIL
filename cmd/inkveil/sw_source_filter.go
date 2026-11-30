package main

import (
 "context"
 "os"
 "sort"
 "strings"
 "time"
)

func swLibraryOnly(id string) bool {
 if !suwayomiEnabled() || !suwayomiLibraryMode() || id=="" || id=="0" {return false}
 for _,v:=range strings.Fields(strings.ReplaceAll(os.Getenv("INKVEIL_SUWAYOMI_LIBRARY_SOURCES"),","," ")){if v==id{return true}}
 return false
}
func swHasSourceSelection() bool {
 return strings.TrimSpace(os.Getenv("INKVEIL_SUWAYOMI_SEARCH_SOURCES"))!="" || strings.TrimSpace(os.Getenv("INKVEIL_SUWAYOMI_LIBRARY_SOURCES"))!=""
}
// Explicit source selection limits discovery, not existing library reading.
func swDiscoveryAllowed(c discoveryCard) bool {
 if c.Source!="Suwayomi" {return true}
 if !swHasSourceSelection() {return true}
 return suwayomiGlobalSource(c.SourceID)||swLibraryOnly(c.SourceID)
}
type swSourceOption struct{ID,Name,Value,Mode string}
func swSourceOptions(ctx context.Context) []swSourceOption {
 ctx,cancel:=context.WithTimeout(ctx,2*time.Second);defer cancel()
 sources,e:=suwayomiSources(ctx);if e!=nil{return nil}
 out:=[]swSourceOption{}
 for id,name:=range sources{if swLibraryOnly(id){out=append(out,swSourceOption{id,name,"sw:"+id,"Library Only"})}else if suwayomiGlobalSource(id){out=append(out,swSourceOption{id,name,"sw:"+id,"Global Search"})}}
 sort.Slice(out,func(i,j int)bool{return out[i].ID<out[j].ID})
 return out
}
