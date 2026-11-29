package ai

import (
 "encoding/json"
 "fmt"
 "net/url"
 "os"
 "path/filepath"
 "strings"
)

type Settings struct {
 Enabled bool `json:"enabled"`
 Provider string `json:"provider"`
 Model string `json:"model"`
 Runtime string `json:"runtime"`
 Endpoint string `json:"endpoint"`
 Threads int `json:"threads"`
 ContextSize int `json:"context_size"`
 MaxTokens int `json:"max_tokens"`
 Timeout int `json:"timeout_seconds"`
}
func Defaults() Settings {provider:="llamacpp";if EmbeddedAvailable(){provider="embedded"};return Settings{Provider:provider,Model:"qwen2.5-1.5b-instruct-q4_k_m.gguf",Runtime:"llama-server",Endpoint:"http://127.0.0.1:11434",Threads:4,ContextSize:4096,MaxTokens:2048,Timeout:180}}
func DataDir()(string,error){
 exe,e:=os.Executable();if e!=nil{return "",e};exe,e=filepath.EvalSymlinks(exe);if e!=nil{return "",e}
 return filepath.Clean(filepath.Join(filepath.Dir(exe),"..","var","command-studio")),nil
}
func LocalURL(raw string)error{
 u,e:=url.Parse(raw);if e!=nil||u==nil||u.Scheme!="http"||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Opaque!=""{return fmt.Errorf("endpoint must be a local HTTP URL")}
 switch u.Hostname(){case "127.0.0.1","::1":return nil};return fmt.Errorf("use a numeric loopback address (127.0.0.1 or ::1)")
}
func (s Settings) Validate()error{
 switch s.Provider{case "embedded":if filepath.Base(s.Model)!=s.Model||!strings.HasSuffix(s.Model,".gguf"){return fmt.Errorf("select a GGUF filename")}
 case "llamacpp":if s.Runtime==""||filepath.Base(s.Model)!=s.Model||!strings.HasSuffix(s.Model,".gguf"){return fmt.Errorf("select a GGUF filename and llama-server executable")}
 case "ollama","openai-compatible":if e:=LocalURL(s.Endpoint);e!=nil{return e};if strings.TrimSpace(s.Model)==""{return fmt.Errorf("model required")}
 case "rules":default:return fmt.Errorf("unknown provider")}
 if s.Threads<1||s.Threads>128||s.ContextSize<1024||s.ContextSize>32768||s.MaxTokens<128||s.MaxTokens>=s.ContextSize||s.Timeout<5||s.Timeout>1800{return fmt.Errorf("invalid inference limits")}
 return nil
}
func Load(dir string)(Settings,error){s:=Defaults();b,e:=os.ReadFile(filepath.Join(dir,"settings.json"));if os.IsNotExist(e){return s,nil};if e!=nil{return s,e};if e=json.Unmarshal(b,&s);e!=nil{return s,e};return s,s.Validate()}
func Save(dir string,s Settings)error{if e:=s.Validate();e!=nil{return e};if e:=os.MkdirAll(dir,0700);e!=nil{return e};b,e:=json.MarshalIndent(s,"","  ");if e!=nil{return e};f,e:=os.CreateTemp(dir,".settings-");if e!=nil{return e};defer os.Remove(f.Name());_,e=f.Write(b);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce};return os.Rename(f.Name(),filepath.Join(dir,"settings.json"))}
