package webui
import("database/sql";"encoding/json";"fmt";"os";"path/filepath";"strings";_ "modernc.org/sqlite")
type storedRun struct{Run Run `json:"run"`;Fingerprint string `json:"fingerprint"`;Definition string `json:"definition"`}
func(m *RunManager) openHistory()error{
 dir:=filepath.Join(m.root,".studio","state");legacy:=filepath.Join(m.root,".wizard","state");if _,e:=os.Stat(dir);os.IsNotExist(e){if info,e:=os.Stat(legacy);e==nil&&info.IsDir(){dir=legacy}};if e:=os.MkdirAll(dir,0700);e!=nil{return e}
 path:=filepath.Join(dir,"history.sqlite");file,e:=os.OpenFile(path,os.O_CREATE|os.O_RDWR,0600);if e!=nil{return e};if e=file.Close();e!=nil{return e}
 db,e:=sql.Open("sqlite",path);if e!=nil{return e};db.SetMaxOpenConns(1)
 if _,e=db.Exec("CREATE TABLE IF NOT EXISTS runs (id TEXT PRIMARY KEY, data BLOB NOT NULL)");e!=nil{db.Close();return e};m.db=db
 rows,e:=db.Query("SELECT data FROM runs");if e!=nil{return e};defer rows.Close()
 for rows.Next(){var b []byte;if e=rows.Scan(&b);e!=nil{return e};var st storedRun;if e=json.Unmarshal(b,&st);e!=nil{return e};r:=st.Run;r.Fingerprint=st.Fingerprint;r.Definition=st.Definition;if r.Status=="running"{r.Status="interrupted"};m.runs[r.ID]=&r};if e=rows.Err();e!=nil{return e};rows.Close()
 // Import old JSON runs once; these lack fingerprints and cannot be safely resumed.
 entries,_:=os.ReadDir(dir);for _,v:=range entries{if v.IsDir()||!strings.HasSuffix(v.Name(),".json"){continue};b,e:=os.ReadFile(filepath.Join(dir,v.Name()));if e!=nil{continue};var r Run;if json.Unmarshal(b,&r)!=nil||r.ID==""{continue};if _,ok:=m.runs[r.ID];ok{continue};if r.Status=="running"{r.Status="interrupted"};m.runs[r.ID]=&r;if e=m.persist(&r);e!=nil{return e}}
 return nil
}
func(m *RunManager) persist(r *Run)error{
 if m.db==nil{return fmt.Errorf("history database unavailable")}
 snapshot:=m.snapshot(r);data,e:=json.Marshal(storedRun{snapshot,r.Fingerprint,r.Definition});if e!=nil{return e};_,e=m.db.Exec("INSERT INTO runs(id,data) VALUES(?,?) ON CONFLICT(id) DO UPDATE SET data=excluded.data",r.ID,data);return e
}
