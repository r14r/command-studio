package ai

import (
 "encoding/json"
 "net/http"
)
func(a *Admin) registerCatalog(mux *http.ServeMux){
 reply:=func(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(v)}
 fail:=func(w http.ResponseWriter,e error){w.Header().Set("Content-Type","application/json");w.WriteHeader(400);reply(w,map[string]string{"error":e.Error()})}
 decode:=func(w http.ResponseWriter,r *http.Request,v any)error{d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,65536));d.DisallowUnknownFields();return d.Decode(v)}
 mux.HandleFunc("GET /api/ai/catalog",func(w http.ResponseWriter,r *http.Request){a.catalogMu.Lock();defer a.catalogMu.Unlock();c,e:=loadCatalog(a.Dir);if e!=nil{fail(w,e);return};reply(w,c)})
 mux.HandleFunc("POST /api/ai/catalog",func(w http.ResponseWriter,r *http.Request){a.catalogMu.Lock();defer a.catalogMu.Unlock();var c Catalog;if e:=decode(w,r,&c);e!=nil{fail(w,e);return};if e:=saveCatalog(a.Dir,c);e!=nil{fail(w,e);return};reply(w,c)})
 mux.HandleFunc("POST /api/ai/discover",func(w http.ResponseWriter,r *http.Request){var p ProviderProfile;if e:=decode(w,r,&p);e!=nil{fail(w,e);return};list,e:=discoverModels(r.Context(),a.Dir,p);if e!=nil{fail(w,e);return};reply(w,list)})
 mux.HandleFunc("POST /api/ai/huggingface/search",func(w http.ResponseWriter,r *http.Request){var req struct{Query string};if e:=decode(w,r,&req);e!=nil{fail(w,e);return};list,e:=searchHuggingFace(r.Context(),req.Query);if e!=nil{fail(w,e);return};reply(w,list)})
 mux.HandleFunc("POST /api/ai/activate",func(w http.ResponseWriter,r *http.Request){a.catalogMu.Lock();defer a.catalogMu.Unlock();var req struct{Provider string;Model string};if e:=decode(w,r,&req);e!=nil{fail(w,e);return};c,e:=loadCatalog(a.Dir);if e!=nil{fail(w,e);return};old,e:=Load(a.Dir);if e!=nil{fail(w,e);return};s,e:=c.resolve(req.Provider,req.Model,old.Enabled);if e==nil{e=Save(a.Dir,s)};if e!=nil{fail(w,e);return};reply(w,s)})
}
