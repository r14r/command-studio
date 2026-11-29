package ai

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"
)

// ProviderProfile separates connection/runtime settings from model identifiers.
type ProviderProfile struct {
 ID string `json:"id"`
 Name string `json:"name"`
 Kind string `json:"kind"`
 DefaultModel string `json:"default_model"`
 Runtime string `json:"runtime"`
 Endpoint string `json:"endpoint"`
 Threads int `json:"threads"`
 ContextSize int `json:"context_size"`
 MaxTokens int `json:"max_tokens"`
 Timeout int `json:"timeout_seconds"`
}
type ModelProfile struct {
 ID string `json:"id"`
 Name string `json:"name"`
 Provider string `json:"provider"`
 Model string `json:"model"`
 Repository string `json:"repository,omitempty"`
}
type Catalog struct {
 Providers []ProviderProfile `json:"providers"`
 Models []ModelProfile `json:"models"`
}
func (p ProviderProfile) settings(model string, enabled bool) Settings {
 return Settings{Enabled:enabled,Provider:p.Kind,Model:model,Runtime:p.Runtime,Endpoint:p.Endpoint,Threads:p.Threads,ContextSize:p.ContextSize,MaxTokens:p.MaxTokens,Timeout:p.Timeout}
}
func (c Catalog) provider(id string)(ProviderProfile,bool){for _,p:=range c.Providers{if p.ID==id{return p,true}};return ProviderProfile{},false}
func (c Catalog) model(id string)(ModelProfile,bool){for _,m:=range c.Models{if m.ID==id{return m,true}};return ModelProfile{},false}
func loadCatalog(dir string)(Catalog,error){
 var c Catalog
 b,e:=os.ReadFile(filepath.Join(dir,"ai-catalog.json"))
 if os.IsNotExist(e){
  s,e:=Load(dir);if e!=nil{return c,e}
  p:=ProviderProfile{ID:"default",Name:s.Provider,Kind:s.Provider,Runtime:s.Runtime,Endpoint:s.Endpoint,Threads:s.Threads,ContextSize:s.ContextSize,MaxTokens:s.MaxTokens,Timeout:s.Timeout}
  if p.Kind=="embedded"{p.Name="HuggingFace LLM"};c.Providers=[]ProviderProfile{p};c.Models=[]ModelProfile{}
  if s.Provider!="rules"{c.Models=append(c.Models,ModelProfile{ID:"default-model",Name:s.Model,Provider:p.ID,Model:s.Model});c.Providers[0].DefaultModel="default-model"}
  return c,nil
 }
 if e!=nil{return c,e};e=json.Unmarshal(b,&c);if e==nil{for i:=range c.Providers{p:=&c.Providers[i];if p.Kind=="llamacpp"{p.Kind="embedded";p.Runtime=""};if p.Kind=="embedded"&&(p.Name=="embedded"||p.Name=="llamacpp"||p.Name=="Embedded Go LLM"){p.Name="HuggingFace LLM"}}};return c,e
}
func (c Catalog) validate()error{
 ids:=map[string]bool{}
 for _,p:=range c.Providers{
  if !safeName(p.ID,120)||!safeName(p.Name,120)||ids[p.ID]{return fmt.Errorf("invalid or duplicate provider ID/name")};ids[p.ID]=true
  sample:="model";if p.Kind=="embedded"{sample="model.gguf"}
  if e:=p.settings(sample,false).Validate();e!=nil{return fmt.Errorf("%s: %w",p.Name,e)}
 }
 ids=map[string]bool{}
 for _,m:=range c.Models{
  if !safeName(m.ID,120)||!safeName(m.Name,200)||ids[m.ID]{return fmt.Errorf("invalid or duplicate model ID/name")};ids[m.ID]=true
  p,ok:=c.provider(m.Provider);if !ok||p.Kind=="rules"{return fmt.Errorf("model %s requires an inference provider",m.Name)}
  if m.Repository!=""&&(!hfRepoPattern.MatchString(m.Repository)||!hfFilePattern.MatchString(m.Model)||p.Kind!="embedded"){return fmt.Errorf("invalid Hugging Face model reference")};if strings.TrimSpace(m.Model)==""{return fmt.Errorf("model identifier required")}
  if e:=p.settings(m.Model,false).Validate();e!=nil{return e}
 }
 for _,p:=range c.Providers{if p.DefaultModel!=""{m,ok:=c.model(p.DefaultModel);if !ok||m.Provider!=p.ID{return fmt.Errorf("default model must belong to provider %s",p.Name)}}}
 return nil
}
func saveCatalog(dir string,c Catalog)error{
 if e:=c.validate();e!=nil{return e}
 if e:=os.MkdirAll(dir,0700);e!=nil{return e}
 b,e:=json.MarshalIndent(c,"","  ");if e!=nil{return e}
 f,e:=os.CreateTemp(dir,".ai-catalog-");if e!=nil{return e};defer os.Remove(f.Name())
 _,e=f.Write(b);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce};return os.Rename(f.Name(),filepath.Join(dir,"ai-catalog.json"))
}
func (c Catalog) resolve(provider,model string,enabled bool)(Settings,error){
 p,ok:=c.provider(provider);if !ok{return Settings{},fmt.Errorf("unknown provider")}
 if p.Kind=="rules"{s:=p.settings("",enabled);return s,s.Validate()}
 if model==""{model=p.DefaultModel}
 m,ok:=c.model(model);if !ok||m.Provider!=p.ID{return Settings{},fmt.Errorf("select a model belonging to this provider")}
 s:=p.settings(m.Model,enabled);return s,s.Validate()
}
func discoverModels(ctx context.Context,dir string,p ProviderProfile)([]string,error){
 result:=map[string]bool{}
 switch p.Kind{
 case "embedded":
  for _,m:=range Models(dir){if m.Installed{result[m.File]=true}}
  root,e:=ModelDir();if e!=nil{return nil,e}
  for _,folder:=range []string{root,filepath.Join(dir,"models"),filepath.Join(filepath.Dir(root),"huggingface","gguf")}{
   entries,e:=os.ReadDir(folder);if os.IsNotExist(e){continue};if e!=nil{return nil,e}
   for _,entry:=range entries{if !entry.IsDir()&&strings.HasSuffix(entry.Name(),".gguf"){result[entry.Name()]=true}}
  }
 case "ollama","openai-compatible":
  if e:=LocalURL(p.Endpoint);e!=nil{return nil,e}
  url:=strings.TrimRight(p.Endpoint,"/");if p.Kind=="ollama"{url+="/api/tags"}else{url+="/models"}
  ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
  req,e:=http.NewRequestWithContext(ctx,"GET",url,nil);if e!=nil{return nil,e}
  resp,e:=localClient().Do(req);if e!=nil{return nil,e};defer resp.Body.Close()
  if resp.StatusCode!=200{return nil,fmt.Errorf("model discovery HTTP %d",resp.StatusCode)}
  var body struct{Models []struct{Name string;Model string};Data []struct{ID string}}
  if e=json.NewDecoder(io.LimitReader(resp.Body,2<<20)).Decode(&body);e!=nil{return nil,e}
  for _,m:=range body.Models{n:=m.Name;if n==""{n=m.Model};if n!=""{result[n]=true}}
  for _,m:=range body.Data{if m.ID!=""{result[m.ID]=true}}
 case "rules":
 default:return nil,fmt.Errorf("unknown provider")
 }
 list:=[]string{};for n:=range result{list=append(list,n)};sort.Strings(list);return list,nil
}
