package webui
import("context";"fmt";"io";"time";"github.com/r14r/command-studio/src/application")
func(s *Server)RunCLI(ctx context.Context,id string,workflow bool,values map[string]string,out io.Writer)error{
 if out==nil{out=io.Discard}
 var params []application.Parameter
 if workflow{w,ok:=s.Catalog.Workflows[id];if !ok{return fmt.Errorf("unknown workflow %s",id)};params=w.Parameters}else{c,ok:=s.Catalog.Commands[id];if !ok{return fmt.Errorf("unknown command %s",id)};params=c.Parameters}
 allowed:=map[string]bool{};for _,p:=range params{allowed[p.Name]=true}
 for key:=range values{if !allowed[key]{return fmt.Errorf("unknown parameter %s",key)}}
 s.manager.init(s.Root);if s.manager.initErr!=nil{return s.manager.initErr};defer s.manager.db.Close()
 s.providers.Root=s.Root;s.providers.Justfile=s.Justfile;s.providers.Catalog=s.Catalog
 run,e:=s.startContext(ctx,id,workflow,values,true,"",out);if e!=nil{return e}
 ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop()
 for range ticker.C{r,ok:=s.manager.get(run);if !ok{return fmt.Errorf("run disappeared")};if r.Status=="running"{continue}
  for _,st:=range r.Steps{fmt.Fprintf(out,"[%s] %s (%.2fs)",st.Status,st.ID,st.Duration);if st.Error!=""{fmt.Fprintf(out,": %s",st.Error)};fmt.Fprintln(out)}
  if r.Status!="success"{if ctx.Err()!=nil{return ctx.Err()};return fmt.Errorf("run %s: %s %s",id,r.Status,r.Error)}
  fmt.Fprintf(out,"[OK] %s\n",id);return nil
 };return nil
}
