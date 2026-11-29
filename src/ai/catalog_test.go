package ai

import (
 "context"
 "net/http"
 "net/http/httptest"
 "testing"
)
func TestCatalogRoundTrip(t *testing.T){
 dir:=t.TempDir();c,e:=loadCatalog(dir);if e!=nil{t.Fatal(e)}
 if len(c.Providers)!=1{t.Fatal("missing migrated provider")}
 if e=saveCatalog(dir,c);e!=nil{t.Fatal(e)}
 c,e=loadCatalog(dir);if e!=nil{t.Fatal(e)}
 p:=c.Providers[0];s,e:=c.resolve(p.ID,p.DefaultModel,true);if e!=nil||!s.Enabled{t.Fatalf("resolve: %v",e)}
 c.Providers=nil;if e=saveCatalog(dir,c);e==nil{t.Fatal("orphaned model accepted")}
}
func TestCatalogDiscovery(t *testing.T){
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/api/tags"{t.Errorf("path %s",r.URL.Path)};w.Write([]byte(`{"models":[{"name":"qwen:1.5b"}]}`))}));defer srv.Close()
 got,e:=discoverModels(context.Background(),t.TempDir(),ProviderProfile{Kind:"ollama",Endpoint:srv.URL});if e!=nil||len(got)!=1||got[0]!="qwen:1.5b"{t.Fatalf("%v %v",got,e)}
}
