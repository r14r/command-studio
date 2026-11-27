package config
import("fmt";"reflect")
func mergeLegacyMap[V any](dst *map[string]V,src map[string]V)error{
 if *dst==nil{*dst=map[string]V{}}
 for k,v:=range src{if current,ok:=(*dst)[k];ok&&!reflect.DeepEqual(current,v){return fmt.Errorf("legacy metadata conflict: %s",k)};(*dst)[k]=v}
 return nil
}
func MergeLegacy(dst,src *Config)error{
 if len(src.Catalog)>0{return fmt.Errorf("legacy sidecar contains universal catalog entries; merge manually")}
 if e:=mergeLegacyMap(&dst.Groups,src.Groups);e!=nil{return e}
 if e:=mergeLegacyMap(&dst.Recipes,src.Recipes);e!=nil{return e}
 if e:=mergeLegacyMap(&dst.Patterns,src.Patterns);e!=nil{return e}
 if !reflect.DeepEqual(src.Studio,Settings{}){if !reflect.DeepEqual(dst.Studio,Settings{})&&!reflect.DeepEqual(dst.Studio,src.Studio){return fmt.Errorf("legacy settings conflict")};dst.Studio=src.Studio}
 if !reflect.DeepEqual(src.Defaults,Recipe{}){if !reflect.DeepEqual(dst.Defaults,Recipe{})&&!reflect.DeepEqual(dst.Defaults,src.Defaults){return fmt.Errorf("legacy defaults conflict")};dst.Defaults=src.Defaults}
 return nil
}
