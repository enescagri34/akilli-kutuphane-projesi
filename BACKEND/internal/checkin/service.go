// Package checkin manages user-initiated sessions separately from radar sessions.
package checkin

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "regexp"
 "strings"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgconn"
 "github.com/jackc/pgx/v5/pgxpool"
 "golang.org/x/crypto/bcrypt"
)

var (
 ErrInvalid = errors.New("gecersiz kullanici adi veya sifre")
 ErrExists = errors.New("kullanici adi kullaniliyor")
 ErrCredentials = errors.New("kullanici adi veya sifre yanlis")
 ErrUnauthorized = errors.New("oturum gecersiz veya suresi dolmus")
 ErrUnavailable = errors.New("masa icin guncel ve onaylanmis varlik gerekli")
 ErrConflict = errors.New("masa veya kullanici zaten aktif oturumda")
 ErrNoSession = errors.New("aktif kullanici oturumu yok")
)

var usernameRE = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)

type Service struct {
 Pool *pgxpool.Pool
 Now func() time.Time
 StaleAfter time.Duration
 WarningAfter time.Duration
}

func New(pool *pgxpool.Pool, stale, warning time.Duration) *Service {
 return &Service{Pool:pool,Now:time.Now,StaleAfter:stale,WarningAfter:warning}
}

func normalize(username string) string { return strings.ToLower(strings.TrimSpace(username)) }

func validRegistration(username, password string) bool {
 return usernameRE.MatchString(normalize(username)) && len(password)>=8 && len(password)<=72
}

func isUnique(err error) bool {
 var pgErr *pgconn.PgError
 return errors.As(err,&pgErr) && pgErr.Code=="23505"
}

func (s *Service) Register(ctx context.Context, username, password string) (string,error) {
 if !validRegistration(username,password) { return "",ErrInvalid }
 hash,err := bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)
 if err!=nil {return "",err}
 var userID int64
 err=s.Pool.QueryRow(ctx,`INSERT INTO app_users(username,password_hash) VALUES($1,$2) RETURNING id`,
  normalize(username),string(hash)).Scan(&userID)
 if isUnique(err){return "",ErrExists}
 if err!=nil{return "",err}
 return s.issueToken(ctx,userID)
}

func (s *Service) Login(ctx context.Context, username,password string)(string,error){
 var userID int64
 var hash string
 err:=s.Pool.QueryRow(ctx,`SELECT id,password_hash FROM app_users WHERE username=$1`,
  normalize(username)).Scan(&userID,&hash)
 if errors.Is(err,pgx.ErrNoRows){return "",ErrCredentials}
 if err!=nil{return "",err}
 if bcrypt.CompareHashAndPassword([]byte(hash),[]byte(password))!=nil{return "",ErrCredentials}
 return s.issueToken(ctx,userID)
}

func (s *Service) issueToken(ctx context.Context,id int64)(string,error){
 bytes:=make([]byte,32)
 if _,err:=rand.Read(bytes);err!=nil{return "",err}
 token:=hex.EncodeToString(bytes)
 h:=sha256.Sum256([]byte(token))
 _,err:=s.Pool.Exec(ctx,`INSERT INTO auth_tokens(token_hash,user_id,expires_at) VALUES($1,$2,$3)`,
  hex.EncodeToString(h[:]),id,s.Now().Add(12*time.Hour))
 return token,err
}

func (s *Service) Authenticate(ctx context.Context,token string)(int64,error){
 if len(token)!=64{return 0,ErrUnauthorized}
 if _,err:=hex.DecodeString(token);err!=nil{return 0,ErrUnauthorized}
 h:=sha256.Sum256([]byte(token))
 var id int64
 err:=s.Pool.QueryRow(ctx,`SELECT user_id FROM auth_tokens WHERE token_hash=$1 AND expires_at>$2`,
  hex.EncodeToString(h[:]),s.Now()).Scan(&id)
 if errors.Is(err,pgx.ErrNoRows){return 0,ErrUnauthorized}
 return id,err
}

func (s *Service) Logout(ctx context.Context,token string) error {
 h:=sha256.Sum256([]byte(token))
 _,err:=s.Pool.Exec(ctx,`DELETE FROM auth_tokens WHERE token_hash=$1`,hex.EncodeToString(h[:]))
 return err
}

type Session struct {
 ID int64 `json:"id"`
 DeskID int `json:"desk_id"`
 DeskNumber string `json:"desk_number"`
 StartedAt time.Time `json:"started_at"`
 AbsentSince *time.Time `json:"absent_since"`
 AbsenceWarning bool `json:"absence_warning"`
}

func (s *Service) Mine(ctx context.Context,userID int64)(*Session,error){
 var x Session
 err:=s.Pool.QueryRow(ctx,`
 SELECT c.id,c.desk_id,d.desk_number,c.started_at,c.absent_since
 FROM user_checkins c JOIN desks d ON d.id=c.desk_id
 WHERE c.user_id=$1 AND c.ended_at IS NULL`,userID).
 Scan(&x.ID,&x.DeskID,&x.DeskNumber,&x.StartedAt,&x.AbsentSince)
 if errors.Is(err,pgx.ErrNoRows){return nil,nil}
 if err!=nil{return nil,err}
 x.AbsenceWarning=x.AbsentSince!=nil && s.Now().Sub(*x.AbsentSince)>=s.WarningAfter
 return &x,nil
}

// Start checks the real desk's validated sensor status under FOR UPDATE.
// Database unique indexes guarantee at most one active desk per user and vice versa.
func (s *Service) Start(ctx context.Context,userID int64,deskID int)(*Session,error){
 var created int64
 err:=pgx.BeginFunc(ctx,s.Pool,func(tx pgx.Tx)error{
  var status string
  var present,sim bool
  var seen *time.Time
  err:=tx.QueryRow(ctx,`SELECT status,presence,is_simulated,last_seen
   FROM desks WHERE id=$1 FOR UPDATE`,deskID).Scan(&status,&present,&sim,&seen)
  if errors.Is(err,pgx.ErrNoRows){return ErrUnavailable}
  if err!=nil{return err}
  if sim||!present||seen==nil||s.Now().Sub(*seen)>s.StaleAfter||status!="occupied"{return ErrUnavailable}
  err=tx.QueryRow(ctx,`INSERT INTO user_checkins(desk_id,user_id,started_at)
   VALUES($1,$2,$3) RETURNING id`,deskID,userID,s.Now()).Scan(&created)
  if isUnique(err){return ErrConflict}
  return err
 })
 if err!=nil{return nil,err}
 return s.Mine(ctx,userID)
}

func (s *Service) End(ctx context.Context,userID int64,deskID int)error{
 tag,err:=s.Pool.Exec(ctx,`UPDATE user_checkins
 SET ended_at=$3 WHERE user_id=$1 AND desk_id=$2 AND ended_at IS NULL`,userID,deskID,s.Now())
 if err!=nil{return err}
 if tag.RowsAffected()==0{return ErrNoSession}
 return nil
}
