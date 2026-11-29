package ai

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
)
type HFResult struct {
 Repository string `json:"repository"`
 File string `json:"file"`
}
var hfRepoPattern=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9][A-Za-z0-9_.-]*$")
var hfFilePattern=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]*[.]gguf$")
func searchHuggingFace(ctx context.Context,query string)([]HFResult,error){
 ctx,cancel:=context.WithTimeout(ctx,25*time.Second);defer cancel()
 client:=&http.Client{Timeout:20*time.Second}
 q:=url.Values{"search":{strings.TrimSpace(query)},"filter":{"gguf"},"sort":{"downloads"},"direction":{"-1"},"limit":{"20"},"full":{"true"}}
 req,e:=http.NewRequestWithContext(ctx,"GET","https://huggingface.co/api/models?"+q.Encode(),nil);if e!=nil{return nil,e}
 resp,e:=client.Do(req);if e!=nil{return nil,e};defer resp.Body.Close()
 if resp.StatusCode!=200{return nil,fmt.Errorf("Hugging Face search HTTP %d",resp.StatusCode)}
 var models []struct{ID string `json:"id"`;Private bool `json:"private"`;Gated any `json:"gated"`;Disabled bool `json:"disabled"`;Siblings []struct{File string `json:"rfilename"`} `json:"siblings"`}
 if e=json.NewDecoder(io.LimitReader(resp.Body,8<<20)).Decode(&models);e!=nil{return nil,e}
 results:=[]HFResult{}
 for _,m:=range models{if m.Private||m.Disabled||m.Gated!=false||!hfRepoPattern.MatchString(m.ID){continue};for _,f:=range m.Siblings{if hfFilePattern.MatchString(f.File)&&strings.Contains(strings.ToLower(f.File),"q4_k_m")&&!strings.Contains(strings.ToLower(f.File),"-of-"){results=append(results,HFResult{Repository:m.ID,File:f.File})}}}
 return results,nil
}
