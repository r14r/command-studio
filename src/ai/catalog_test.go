package ai

import (
 "context"
 "net/http"
 "net/http/httptest"
 "testing"
)
func TestCatalogRoundTrip(t *testing.T){
 dir:=t.TempDir()
 settings:=Defaults();settings.Provider="embedded";settings.Model="test.gguf"
 if e:=Save(dir,settings);e!=nil{t.Fatal(e)}
 c,e:=loadCatalog(dir);if e!=nil{t.Fatal(e)}
 if len(c.Providers)!=1||len(c.Models)!=1{t.Fatal("missing migrated provider or model")}
 if e=saveCatalog(dir,c);e!=nil{t.Fatal(e)}
 c,e=loadCatalog(dir);if e!=nil{t.Fatal(e)}
 p:=c.Providers[0];s,e:=c.resolve(p.ID,p.DefaultModel,true);if e!=nil||!s.Enabled||s.Provider!="embedded"||s.Model!="test.gguf"{t.Fatalf("resolve: %v",e)}
 c.Providers=nil;if e=saveCatalog(dir,c);e==nil{t.Fatal("orphaned model accepted")}
}
func TestCatalogDiscovery(t *testing.T){
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/api/tags"{t.Errorf("path %s",r.URL.Path)};w.Write([]byte(`{"models":[{"name":"qwen:1.5b"}]}`))}));defer srv.Close()
 got,e:=discoverModels(context.Background(),t.TempDir(),ProviderProfile{Kind:"ollama",Endpoint:srv.URL});if e!=nil||len(got)!=1||got[0]!="qwen:1.5b"{t.Fatalf("%v %v",got,e)}
}

func TestCatalogRulesWithoutModel(t *testing.T){
 dir:=t.TempDir()
 s:=Defaults();s.Provider="rules";s.Model=""
 if e:=Save(dir,s);e!=nil{t.Fatal(e)}
 c,e:=loadCatalog(dir);if e!=nil{t.Fatal(e)}
 if len(c.Providers)!=1||len(c.Models)!=0{t.Fatal("rules must not require a model")}
 if e=saveCatalog(dir,c);e!=nil{t.Fatal(e)}
 resolved,e:=c.resolve(c.Providers[0].ID,"",true)
 if e!=nil||resolved.Provider!="rules"||!resolved.Enabled{t.Fatalf("resolve rules: %v",e)}
 c.Providers=nil
 if e=saveCatalog(dir,c);e!=nil{t.Fatalf("empty catalog should be valid: %v",e)}
}
