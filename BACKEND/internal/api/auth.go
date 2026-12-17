package api

import (
 "errors"
 "net/http"
 "strings"

 "github.com/gin-gonic/gin"
 "smartlibrary/internal/checkin"
)

type credentials struct{
 Username string `json:"username"`
 Password string `json:"password"`
}

func (h *Handler) initAuth(api *gin.RouterGroup){
 if h.Checkins==nil{return}
 api.POST("/auth/register",h.registerUser)
 api.POST("/auth/login",h.loginUser)
 api.POST("/auth/logout",h.logoutUser)
 api.GET("/me/checkin",h.myCheckin)
 api.POST("/desks/:id/checkin",h.startCheckin)
 api.POST("/desks/:id/checkout",h.endCheckin)
}

func (h *Handler) userToken(c *gin.Context)(int64,string,bool){
 value:=c.GetHeader("Authorization")
 if !strings.HasPrefix(value,"Bearer ") {
  fail(c,http.StatusUnauthorized,"oturum acmaniz gerekiyor")
  return 0,"",false
 }
 token:=strings.TrimPrefix(value,"Bearer ")
 id,err:=h.Checkins.Authenticate(c.Request.Context(),token)
 if errors.Is(err,checkin.ErrUnauthorized){
  fail(c,http.StatusUnauthorized,"oturum suresi doldu; tekrar giris yapin")
  return 0,"",false
 }
 if err!=nil{internal(c,err);return 0,"",false}
 return id,token,true
}

func (h *Handler) registerUser(c *gin.Context){
 var v credentials
 if err:=c.ShouldBindJSON(&v);err!=nil{fail(c,400,"gecersiz JSON");return}
 token,err:=h.Checkins.Register(c.Request.Context(),v.Username,v.Password)
 switch{
 case errors.Is(err,checkin.ErrInvalid):
  fail(c,400,"kullanici adi 3-32 karakter (harf, sayi, _) ve sifre 8-72 karakter olmali")
 case errors.Is(err,checkin.ErrExists):
  fail(c,409,"kullanici adi zaten alindi")
 case err!=nil:internal(c,err)
 default:c.Header("Cache-Control","no-store");c.JSON(201,gin.H{"token":token})
 }
}

func (h *Handler) loginUser(c *gin.Context){
 var v credentials
 if err:=c.ShouldBindJSON(&v);err!=nil{fail(c,400,"gecersiz JSON");return}
 token,err:=h.Checkins.Login(c.Request.Context(),v.Username,v.Password)
 switch{
 case errors.Is(err,checkin.ErrCredentials):
  fail(c,401,"kullanici adi veya sifre yanlis")
 case err!=nil:internal(c,err)
 default:c.Header("Cache-Control","no-store");c.JSON(200,gin.H{"token":token})
 }
}

func (h *Handler) logoutUser(c *gin.Context){
 _,token,ok:=h.userToken(c);if !ok{return}
 if err:=h.Checkins.Logout(c.Request.Context(),token);err!=nil{internal(c,err);return}
 c.Status(204)
}

func (h *Handler) myCheckin(c *gin.Context){
 id,_,ok:=h.userToken(c);if !ok{return}
 session,err:=h.Checkins.Mine(c.Request.Context(),id)
 if err!=nil{internal(c,err);return}
 c.Header("Cache-Control","no-store")
 c.JSON(200,session)
}

func (h *Handler) startCheckin(c *gin.Context){
 id,_,ok:=h.userToken(c);if !ok{return}
 deskID,valid:=deskID(c);if !valid{return}
 session,err:=h.Checkins.Start(c.Request.Context(),id,deskID)
 switch{
 case errors.Is(err,checkin.ErrUnavailable):
  fail(c,409,"giris icin gercek masada 30 saniye kesintisiz varlik onayi gerekli")
 case errors.Is(err,checkin.ErrConflict):
  fail(c,409,"bu masa veya hesapla zaten aktif giris var")
 case err!=nil:internal(c,err)
 default:c.JSON(201,session)
 }
}

func (h *Handler) endCheckin(c *gin.Context){
 id,_,ok:=h.userToken(c);if !ok{return}
 deskID,valid:=deskID(c);if !valid{return}
 err:=h.Checkins.End(c.Request.Context(),id,deskID)
 switch{
 case errors.Is(err,checkin.ErrNoSession):
  fail(c,404,"bu masada aktif girisiniz yok")
 case err!=nil:internal(c,err)
 default:c.Status(204)
 }
}
