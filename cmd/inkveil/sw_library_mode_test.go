package main
import "testing"
func TestSWLibraryOnlyMode(t *testing.T){
 t.Setenv("INKVEIL_SUWAYOMI_URL",suwayomiOrigin)
 t.Setenv("INKVEIL_SUWAYOMI_PERMISSION","yes")
 t.Setenv("INKVEIL_SUWAYOMI_LIBRARY","yes")
 t.Setenv("INKVEIL_SUWAYOMI_SEARCH_SOURCES","123,456")
 t.Setenv("INKVEIL_SUWAYOMI_LIBRARY_SOURCES","456")
 if suwayomiGlobalSource("456")||!suwayomiGlobalSource("123"){t.Fatal("incorrect global mode")}
 if !swDiscoveryAllowed(discoveryCard{Source:"Suwayomi",SourceID:"456"})||swDiscoveryAllowed(discoveryCard{Source:"Suwayomi",SourceID:"789"}){t.Fatal("incorrect discovery filter")}
 if suwayomiAllowed(suwayomiManga{SourceID:"456"})||!suwayomiAllowed(suwayomiManga{SourceID:"456",InLibrary:true}){t.Fatal("incorrect library authorization")}
}
