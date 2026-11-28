package browser
import("context";"errors";"testing";"time")
func TestWindowWatchIgnoresTransientClosure(t *testing.T){
 states:=[]bool{false,true,false,false};n:=0
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
 e:=watchWindow(ctx,func(context.Context)(bool,error){v:=states[n];n++;return v,nil},time.Millisecond)
 if e!=nil||n!=4{t.Fatal(n,e)}
}
func TestWindowWatchDoesNotTreatErrorsAsClosure(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel();n:=0
 e:=watchWindow(ctx,func(context.Context)(bool,error){n++;return false,errors.New("automation denied")},time.Millisecond)
 if e==nil||n!=3{t.Fatal(n,e)}
}
func TestWindowWatchCancellation(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if e:=watchWindow(ctx,func(context.Context)(bool,error){return true,nil},time.Millisecond);!errors.Is(e,context.Canceled){t.Fatal(e)}
}
