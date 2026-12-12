package ApiAuthPhone

import (
    "context"
    "crypto/hmac"
    "crypto/rand"
    "crypto/sha1"
    "crypto/sha256"
    "crypto/subtle"
    "encoding/json"
	"encoding/base32"
    "encoding/base64"
    "encoding/binary"
    "errors"
    "fmt"
    //"log"
    "math/big"
    "net/http"
    "net/url"
    //"net/smtp"
    "os"
    "regexp"
    "strconv"
    "strings"
    "time"

	qrcode "github.com/skip2/go-qrcode"
    "golang.org/x/crypto/bcrypt"    
    //laravel "go.laravel.com"
    "go.laravel.com/db"
    "go.laravel.com/task"    
    "go.laravel.com/web"
)

type NewPost struct {
    Email     string `json:"email"`
    Password  string `json:"password"`
}
type VerifyReq struct {
    Email     string `json:"email"`
    Code      string `json:"code"`
}
type OtpVerifyReq struct {
    Code      string `json:"code"`
}

type DeleteReq struct {
    Id int64 `json:"id"`
}

type Todo struct {
    ID          int64      `json:"id"`
    Title       string     `json:"title"`
    Content     string     `json:"content"`
    CreatedAt *time.Time   `json:"created_at"`
    UpdatedAt *time.Time   `json:"updated_at"`
}
type User struct {
    Id          int64      `json:"id"`
    Title       string     `json:"title"`
    Content     string     `json:"content"`
    CreatedAt *time.Time   `json:"created_at"`
    UpdatedAt *time.Time   `json:"updated_at"`
}
type userSummary struct {
    ID   int64  `json:"id"`
    Name string `json:"name"`
}

type OutputRes struct {
    Ret         int64       `json:"ret"`
    Message     string      `json:"message"`
    Data        string      `json:"data"`
}
const (
    otpTTL         = 10 * time.Minute
    otpCooldown    = 60 * time.Second
    otpMaxAttempts = 5

    purposeVerifyEmail = "verify_email"
    purposeLogin       = "login"
)
const (
	bcryptCost   = 12
	totpPeriod   = 30 // 秒
	totpDigits   = 6
	totpSkew     = 1 // 前後1ステップ(±30秒)まで許容
	sessionBytes = 32
)
var (
	usernameRE = regexp.MustCompile(`^[a-z0-9_.-]{3,32}$`)
	codeRE     = regexp.MustCompile(`^[0-9]{6}$`)
	b32        = base32.StdEncoding.WithPadding(base32.NoPadding)
)
func normEmail(s string) (string, bool) {
    s = strings.ToLower(strings.TrimSpace(s))
    if len(s) > 254 {
        return "", false
    }
    return s, true
}
var errTooSoon = errors.New("otp requested too soon")

// 暗号論的乱数で 6 桁
func genOTP() (string, error) {
    n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
    if err != nil {
        return "", err
    }
    return fmt.Sprintf("%06d", n.Int64()), nil
}

func otpMailBody(code string, minutes int) string {
    return fmt.Sprintf("認証コード: %s\n\nこのコードは %d 分間有効です。\n心当たりがない場合は、このメールを破棄してください。\n", code, minutes)
}
func hotp(secret string, counter uint64) (string, error) {
	key, err := b32.DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return "", err
	}
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)

	// dynamic truncation
	off := sum[len(sum)-1] & 0x0f
	v := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	mod := uint32(1)
	for i := 0; i < totpDigits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", totpDigits, v%mod), nil
}

func Register(r *web.Request) *web.Response {
    fmt.Printf("# Add-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    user, err := r.JSON[NewPost]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("Email=%s\n", user.Email)
    fmt.Printf("Password=%s\n", user.Password)
    email, ok := normEmail(user.Email)
    fmt.Printf("email=%s\n", email)
    if len(email) == 0 {
        outData = OutputRes{Ret: -1, Message: "error, email = NG", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error, email = NG", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
    }
    if !ok {
        outData = OutputRes{Ret: -1, Message: "error, email", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error, email", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
    }
    if l := len(user.Password); l < 8 || l > 72 { // bcrypt の上限は 72 バイト
        outData = OutputRes{Ret: -1, Message: "password must be 8-72 bytes", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("password must be 8-72 bytes", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
    }  
    hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
    if err != nil {
        outData = OutputRes{Ret: -1, Message: "server error", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    fmt.Printf("hash=%s\n", hash)
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, 
            "INSERT INTO users (name, email, password_hash) VALUES (?, ?, ?)", email , email, hash)
            if err != nil {
                fmt.Printf("err%v\n", err)
                return err
            }
            return err
        },
    )
    if err != nil {
        outData = OutputRes{Ret: -1, Message: "server error", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    //get-user
    user_one, err := db.Select[userSummary](r, "select id, name from users where email = ?", email)
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("user_one.len=%v\n", len(user_one))
    var user_id int64 = 0
    if len(user_one) > 0 {
        user_one_row := user_one[0]
        user_id = user_one_row.ID 
    }
    fmt.Printf("user_id=%v\n", user_id)
    var code string; 
    code, err = genOTP()
    if err != nil {
        outData = OutputRes{Ret: -1, Message: "code error", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("code error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})           
    }       
    fmt.Printf("code=%s\n", code)
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}
func newSecret() (string, error) {
	b := make([]byte, 20) // 160bit = SHA1のブロック長推奨
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return b32.EncodeToString(b), nil
}

func provisioningURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	v := url.Values{}
	v.Set("secret", secret)
	v.Set("issuer", issuer)
	v.Set("algorithm", "SHA1")
	v.Set("digits", strconv.Itoa(totpDigits))
	v.Set("period", strconv.Itoa(totpPeriod))
	return "otpauth://totp/" + label + "?" + v.Encode()
}
func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
func OtpSetup(r *web.Request) *web.Response {
    fmt.Printf("# OtpSetup-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    token := r.BearerToken()
    fmt.Printf("token=%v \n", token)
    //issuer:     env("OTP_ISSUER", "GoOTPApp")
    decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		fmt.Println("デコードエラー:", err)
        return web.Fail(err)
	}
    sum := sha256.Sum256(decoded)
    type OptData struct {
        Id   int64  `json:"id"`
        Name string `json:"name"`
        //OtpSecret      string `json:"otp_secret"`
        OtpEnabled     int64 `json:"otp_enabled"`
        OtpLastCounter int64 `json:"otp_last_counter"`
        Pending        int64 `json:"pending"`
        TokenHash      []byte `json:"token_hash"`
        ExpiresAtNum     int64 `json:"expires_at_num"`
    }    
   var sql string = `SELECT 
        u.id, u.name, u.otp_enabled, u.otp_last_counter, s.pending, s.token_hash , s.expires_at_num
		FROM otp_sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ?`
    fmt.Printf("sql=%v \n", sql)
    opts, err := db.Select[OptData](
        r, sql, sum[:])
    if err != nil {
        return web.Fail(err)
    }
    var opt_id int64 = 0
    var expires_at_num int64 = 0
    var opt_name string
    if len(opts) > 0 {
        opt_row := opts[0]
        opt_id = opt_row.Id
        opt_name = opt_row.Name 
        expires_at_num = opt_row.ExpiresAtNum
    }    
    if opt_id == 0 {
        outData = OutputRes{Ret: -1, Message: "error, otp_sessions = NONE", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error, otp_sessions = NONE", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    fmt.Printf("opt_id=%v \n", opt_id)   
    fmt.Printf("opt_name=%v \n", opt_name)  
    fmt.Printf("expires_at_num=%v \n", expires_at_num) 
    //otp_secret SET
    otp_issuser := env("OTP_ISSUER", "GoOTPApp")
    fmt.Printf("otp_issuser=%v \n", otp_issuser)
	secret, err := newSecret()
	if err != nil {
        fmt.Println("error, secret add", err)
        return web.Fail(err)        
	}    
    
    var sql_update = `UPDATE users 
    SET otp_secret=?, otp_enabled=0, otp_last_counter=0 WHERE id=?`
    fmt.Printf("sql_update=%v \n", sql_update)
    fmt.Printf("opt_id=%v \n", opt_id)
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, sql_update, secret, opt_id)
            if err != nil {
                return err
            }
            return err
        },
    )
    if err != nil {
        fmt.Println("error , INSERT opts", err)
        return web.Fail(err)
    }  
    outData = OutputRes{Ret: 1, Message: "", Data: string("")}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func querySize(r *http.Request, def int) int {
	n, err := strconv.Atoi(r.URL.Query().Get("size"))
	if err != nil || n < 128 || n > 1024 {
		return def
	}
	return n
}

func OtpQRCode(r *web.Request) *web.Response {
    fmt.Printf("# otpQRCode-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    token := r.BearerToken()
    fmt.Printf("token=%v \n", token)

    decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		fmt.Println("デコードエラー:", err)
        return web.Fail(err)
	}
	//fmt.Println(string(decoded))
    sum := sha256.Sum256(decoded)
    //fmt.Printf(" sum=%v \n", sum)
    type OptData struct {
        Id   int64  `json:"id"`
        Name string `json:"name"`
        OtpSecret      string `json:"otp_secret"`
        OtpEnabled     int64 `json:"otp_enabled"`
        OtpLastCounter int64 `json:"otp_last_counter"`
        Pending        int64 `json:"pending"`
        TokenHash      []byte `json:"token_hash"`
        ExpiresAtNum     int64 `json:"expires_at_num"`
    }    
    //u.otp_secret,
    var sql string = `SELECT 
        u.id, u.name, u.otp_secret, u.otp_enabled, u.otp_last_counter, s.pending, s.token_hash , s.expires_at_num
		FROM otp_sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ?`
    fmt.Printf("sql=%v \n", sql)
    opts, err := db.Select[OptData](
        r, sql, sum[:])
    if err != nil {
        return web.Fail(err)
    }
    //fmt.Printf("opts%v \n", opts)    
    var opt_id int64 = 0
    var expires_at_num int64 = 0
    var opt_name string
    var otp_secret string
    if len(opts) > 0 {
        opt_row := opts[0]
        opt_id = opt_row.Id
        opt_name = opt_row.Name 
        otp_secret = opt_row.OtpSecret 
        expires_at_num = opt_row.ExpiresAtNum
    }    
    if opt_id == 0 {
        outData = OutputRes{Ret: -1, Message: "error, otp_sessions = NONE", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error, otp_sessions = NONE", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    fmt.Printf("opt_id=%v \n", opt_id) 
    fmt.Printf("otp_secret=%v \n", otp_secret)  
    fmt.Printf("opt_name=%v \n", opt_name)  
    fmt.Printf("expires_at_num=%v \n", expires_at_num)  
    //有効期限の検証 
    now := time.Now()
    sec := now.Unix()  
    expires_at_now := sec + (10 * 60)  
    if expires_at_now < expires_at_num {
        fmt.Println("error expires_at_now = NG", err)
        outData = OutputRes{Ret: -1, Message: "error expires_at_now = NG", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    otp_issuser := env("OTP_ISSUER", "GoOTPApp")
    fmt.Printf("otp_issuser=%v \n", otp_issuser)    
    uri := provisioningURI(otp_issuser, opt_name, otp_secret)
	//size := querySize(r, 320)
    fmt.Printf("uri=%v \n", uri)   
	png, err := qrcode.Encode(uri, qrcode.Medium, 256)
	if err != nil {
        fmt.Println("error qrcode.Encode:", err)
		return web.Fail(err)
	}
    type OutResp struct {
        OtpauthUri   string `json:"otpauth_uri"`
        DataUrl     string `json:"data_url"`
    }     
    b64 := base64.StdEncoding.EncodeToString(png)
    outUri := OutResp{OtpauthUri: uri, DataUrl: "data:image/png;base64," + b64 }
    json2, err := json.Marshal(outUri)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }    
    outData = OutputRes{Ret: 1, Message: "", Data: string(json2)}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func Login(r *web.Request) *web.Response {
    fmt.Printf("# Login-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    user, err := r.JSON[NewPost]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("Email=%s\n", user.Email)
    fmt.Printf("Password=%s\n", user.Password)
    email, ok := normEmail(user.Email)
    fmt.Printf("email=%s\n", email)
    if !ok {
        outData = OutputRes{Ret: -1, Message: "", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error, email", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
    }
    if l := len(user.Password); l < 8 || l > 72 { // bcrypt の上限は 72 バイト
        outData = OutputRes{Ret: -1, Message: "password must be 8-72 bytes", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("password must be 8-72 bytes", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
    }  
    //get-user
    type LoginSummary struct {
        ID   int64  `json:"id"`
        Name string `json:"name"`
        PasswordHash string `json:"password_hash"`
    }
    user_one, err := db.Select[LoginSummary](
        r, "select id, name, password_hash from users where email = ?", email)
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("user_one.len=%v\n", len(user_one))
    var user_id int64 = 0
    var phc string = ""
    if len(user_one) > 0 {
        user_one_row := user_one[0]
        user_id = user_one_row.ID 
        phc = user_one_row.PasswordHash 
    }
    fmt.Printf("user_id=%v\n", user_id)
    fmt.Printf("phc=%v\n", phc)
    //var verified bool
    if bcrypt.CompareHashAndPassword([]byte(phc), []byte(user.Password)) != nil {
        outData = OutputRes{Ret: -1, Message: "error , email OR password NG", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error , email OR password NG", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
    }

    // delete otp_sessions
    fmt.Println("#delete_opts \n")
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, "DELETE FROM otp_sessions WHERE user_id = ?", user_id)
            if err != nil {
                return err
            }
            return err
        },
    )
    if err != nil {
        fmt.Println("error , DELETE otp_sessions", err)
        return web.Fail(err)
    }         
    var code string; 
    now := time.Now()
    sec := now.Unix()         // 秒（int64）  
    expires_at_num := sec + (10 * 60)  
    code, err = genOTP()
    fmt.Println("#insert_opts \n")
    fmt.Printf("code=%s\n", code)
	raw := make([]byte, sessionBytes)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	sum := sha256.Sum256(raw)
    fmt.Printf("sum=%v\n", sum)
    var sql_insert = `INSERT INTO otp_sessions (token_hash, user_id, pending , expires_at_num) 
    VALUES(?, ?, ?, ? )`
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, sql_insert, sum[:] , user_id, 0, expires_at_num)
            if err != nil {
                return err
            }
            return err
        },
    )
    if err != nil {
        fmt.Println("error , INSERT otp_sessions", err)
        return web.Fail(err)
    }        
    token := base64.RawURLEncoding.EncodeToString(raw) 
    type LoginRes struct {
        Token string `json:"token"`
        UserId int64 `json:"user_id"`
    }
    //outParam := fmt.Sprintf(`{"token": "%s"}`, token)
    var outParam = LoginRes{Token: token, UserId: user_id}
    json2, err := json.Marshal(outParam)
    if err != nil {
        fmt.Println("encode token:", err)
        return web.Fail(err)
    }
    outData = OutputRes{Ret: 1, Message: "", Data: string(json2)}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

// OTP を検証する。成功時は OTP を削除 (ワンタイム)。
func checkOTP(userID int64, purpose, code string) (bool, error) {

    return false, nil

}
func verifyTOTP(secret, code string) (bool, int64) {
	cur := time.Now().Unix() / totpPeriod
	for i := -totpSkew; i <= totpSkew; i++ {
		c := cur + int64(i)
		if c < 0 {
			continue
		}
		want, err := hotp(secret, uint64(c))
		if err != nil {
			return false, 0
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return true, c
		}
	}
	return false, 0
}

func OtpVerify(r *web.Request) *web.Response {
    fmt.Printf("# OtpVerify-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    token := r.BearerToken()
    fmt.Printf("token=%v \n", token)
    user, err := r.JSON[OtpVerifyReq]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("Code=%v\n", user.Code)
    decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		fmt.Println("デコードエラー:", err)
        return web.Fail(err)
	}
    sum := sha256.Sum256(decoded)
    type OptData struct {
        Id   int64  `json:"id"`
        Name string `json:"name"`
        OtpSecret      string `json:"otp_secret"`
        OtpEnabled     int64 `json:"otp_enabled"`
        OtpLastCounter int64 `json:"otp_last_counter"`
        Pending        int64 `json:"pending"`
        TokenHash      []byte `json:"token_hash"`
        ExpiresAtNum     int64 `json:"expires_at_num"`
    }    
    var sql string = `SELECT 
        u.id, u.name, u.otp_secret, u.otp_enabled, u.otp_last_counter, s.pending, s.token_hash , s.expires_at_num
		FROM otp_sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ?`
    fmt.Printf("sql=%v \n", sql)
    opts, err := db.Select[OptData](
        r, sql, sum[:])
    if err != nil {
        return web.Fail(err)
    }
    var opt_id int64 = 0
    var expires_at_num int64 = 0
    var opt_name string
    var otp_secret string
    if len(opts) > 0 {
        opt_row := opts[0]
        opt_id = opt_row.Id
        opt_name = opt_row.Name 
        expires_at_num = opt_row.ExpiresAtNum
        otp_secret = opt_row.OtpSecret 
    }    
    if opt_id == 0 {
        outData = OutputRes{Ret: -1, Message: "error, otp_sessions = NONE", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error, otp_sessions = NONE", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    fmt.Printf("opt_id=%v \n", opt_id)   
    fmt.Printf("opt_name=%v \n", opt_name)  
    fmt.Printf("otp_secret=%v \n", otp_secret)  
    fmt.Printf("expires_at_num=%v \n", expires_at_num) 
    fmt.Printf("Code=%v\n", user.Code)
	code := strings.TrimSpace(user.Code)
	if !codeRE.MatchString(code) {
        outData = OutputRes{Ret: -1, Message: "code must be 6 digits", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("code must be 6 digits", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})
	}
	if otp_secret == "" {
        outData = OutputRes{Ret: -1, Message: "call POST /api/otp/setup first", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("call POST /api/otp/setup first", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})
	}
	ok, counter := verifyTOTP(otp_secret, code)
	if !ok {
        fmt.Println("invalid OTP code \n")
        outData = OutputRes{Ret: -1, Message: "invalid OTP code", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error Marshal ,invalid OTP code", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
	}
    fmt.Println("counter=%v \n", counter)
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, "DELETE FROM otp_sessions WHERE token_hash = ?", sum[:])
            if err != nil {
                return err
            }
            return err
        },
    )
    if err != nil {
        fmt.Println("error , DELETE otp_sessions", err)
        return web.Fail(err)
    }      
	raw := make([]byte, sessionBytes)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	sum = sha256.Sum256(raw) 
    fmt.Printf("sum=%v\n", sum)  
    var sql_insert = `INSERT INTO otp_sessions (token_hash, user_id, pending , expires_at_num) 
    VALUES(?, ?, ?, ? )`
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, sql_insert, sum[:] , opt_id, 0, expires_at_num)
            if err != nil {
                return err
            }
            return err
        },
    )
    if err != nil {
        fmt.Println("error , INSERT otp_sessions", err)
        return web.Fail(err)
    }      

    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}
