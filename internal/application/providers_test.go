package application
import("context";"testing")
func TestStaticProvider(t *testing.T){c:=&Catalog{Providers:map[string]Provider{"books":{Type:"static",Values:[]string{"1","2","2"}}}};e:=ProviderEngine{Catalog:c};ps,err:=e.Resolve(context.Background(),[]Parameter{{Name:"book",Provider:"books"}},nil);if err!=nil||len(ps[0].Choices)!=2{t.Fatalf("%+v %v",ps,err)}}
