package checkin

import (
 "context"
 "errors"
 "fmt"
 "os"
 "testing"
 "time"

 "github.com/jackc/pgx/v5/pgxpool"
 "smartlibrary/internal/database"
 "smartlibrary/internal/desk"
)

func TestRegistrationValidation(t *testing.T){
 for _,tc:=range []struct{user,pass string;valid bool}{
  {"enes34","testpass123",true},
  {"AbC","12345678",true},
  {"a","validpassword",false},
  {"space name","validpassword",false},
  {"valid","short",false},
 } {
  if got:=validRegistration(tc.user,tc.pass);got!=tc.valid {
   t.Errorf("registration(%q)=%t expected %t",tc.user,got,tc.valid)
  }
 }
}

func testPool(t *testing.T)*pgxpool.Pool{
 t.Helper()
 url:=os.Getenv("TEST_DATABASE_URL")
 if url==""{t.Skip("TEST_DATABASE_URL yok")}
 ctx:=context.Background()
 schema:=fmt.Sprintf("checkin_test_%d",time.Now().UnixNano())
 admin,err:=pgxpool.New(ctx,url);if err!=nil{t.Fatal(err)}
 if _,err=admin.Exec(ctx,"CREATE SCHEMA "+schema);err!=nil{admin.Close();t.Fatal(err)}
 t.Cleanup(func(){_,_=admin.Exec(context.Background(),"DROP SCHEMA "+schema+" CASCADE");admin.Close()})
 cfg,err:=pgxpool.ParseConfig(url);if err!=nil{t.Fatal(err)}
 cfg.ConnConfig.RuntimeParams["search_path"]=schema
 pool,err:=pgxpool.NewWithConfig(ctx,cfg);if err!=nil{t.Fatal(err)}
 t.Cleanup(pool.Close)
 if err=database.Migrate(ctx,pool);err!=nil{t.Fatal(err)}
 return pool
}

func TestAuthenticatedCheckinAndWarning(t *testing.T){
 pool:=testPool(t);ctx:=context.Background()
 now:=time.Date(2026,12,17,18,0,0,0,time.UTC)
 service:=New(pool,2*time.Minute,30*time.Minute)
 service.Now=func()time.Time{return now}
 token,err:=service.Register(ctx,"Test_User","securePassword123")
 if err!=nil{t.Fatal(err)}
 if _,err=service.Register(ctx,"test_user","securePassword123");!errors.Is(err,ErrExists){t.Fatalf("duplicate user %v",err)}
 if _,err=service.Login(ctx,"test_user","wrongpass");!errors.Is(err,ErrCredentials){t.Fatalf("wrong password %v",err)}
 id,err:=service.Authenticate(ctx,token);if err!=nil||id==0{t.Fatalf("auth %d %v",id,err)}
 if _,err=service.Start(ctx,id,1);!errors.Is(err,ErrUnavailable){t.Fatalf("missing presence %v",err)}
 if _,err=pool.Exec(ctx,`UPDATE desks SET status='occupied', presence=true, last_seen=$1 WHERE id=1`,now);err!=nil{t.Fatal(err)}
 checkin,err:=service.Start(ctx,id,1);if err!=nil{t.Fatal(err)}
 if checkin.DeskID!=1{t.Fatalf("desk id: %+v",checkin)}
 if _,err=service.Start(ctx,id,1);!errors.Is(err,ErrConflict){t.Fatalf("duplicate %v",err)}
 token2,err:=service.Register(ctx,"other_user","securePassword456");if err!=nil{t.Fatal(err)}
 id2,err:=service.Authenticate(ctx,token2);if err!=nil{t.Fatal(err)}
 if _,err=service.Start(ctx,id2,1);!errors.Is(err,ErrConflict){t.Fatalf("claimed desk %v",err)}
 if _,err=pool.Exec(ctx,`UPDATE user_checkins SET absent_since=$1 WHERE id=$2`,now.Add(-31*time.Minute),checkin.ID);err!=nil{t.Fatal(err)}
 mine,err:=service.Mine(ctx,id);if err!=nil||mine==nil||!mine.AbsenceWarning{t.Fatalf("warning %+v %v",mine,err)}
 ds:=desk.NewService(pool,desk.Rules{OccupyConfirm:30*time.Second,GracePeriod:10*time.Minute,StaleAfter:2*time.Minute})
 record,err:=ds.Get(ctx,1);if err!=nil||!record.HasActiveCheckin{t.Fatalf("active checkin flag %+v %v",record,err)}
 if err=service.End(ctx,id,1);err!=nil{t.Fatal(err)}
 record,err=ds.Get(ctx,1);if err!=nil||record.HasActiveCheckin{t.Fatalf("flag after checkout %+v %v",record,err)}
 mine,err=service.Mine(ctx,id);if err!=nil||mine!=nil{t.Fatalf("ended session %+v %v",mine,err)}
 if err=service.Logout(ctx,token);err!=nil{t.Fatal(err)}
 if _,err=service.Authenticate(ctx,token);!errors.Is(err,ErrUnauthorized){t.Fatalf("token not revoked: %v",err)}
}
