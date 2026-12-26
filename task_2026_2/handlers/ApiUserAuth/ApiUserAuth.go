package ApiUserAuth

import (
    "bytes"
    "context"
    "crypto/rand"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "math/big"
    "os"
    "net/http"
    "strings"
    "time"

    "github.com/joho/godotenv"
    "golang.org/x/crypto/bcrypt"    
    //laravel "go.laravel.com"
    "go.laravel.com/db"
    "go.laravel.com/task"    
    "go.laravel.com/web"
)

type NewPost struct {
    Name     string `json:"name"`
    Email     string `json:"email"`
    Password  string `json:"password"`
}
type VerifyReq struct {
    Email     string `json:"email"`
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
type Config struct {
    URL     string  `json:"url"`
    //Headers string  `json:"headers"`
    //Timeout int     `json:"timeout"`// 秒
    Body    string  `json:"body"`
}
type RetParam struct {
    Ret         int64  `json:"ret"`
    Message     string  `json:"message"`
    Data        string  `json:"data"`
}
type SendParam struct {
    Table       string  `json:"table"`
    sql         string  `json:"sql"`
}

const HttpTimeout = 60;
const (
    otpTTL         = 10 * time.Minute
    otpCooldown    = 60 * time.Second
    otpMaxAttempts = 5

    purposeVerifyEmail = "verify_email"
    purposeLogin       = "login"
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

func postSend(cfg Config) RetParam {
    // ボディ JSON をパース（バリデーション目的）
    var bodyObj map[string]any
    if err := json.Unmarshal([]byte(cfg.Body), &bodyObj); err != nil {
       return RetParam{Ret: -1, Message:"body の JSON パース失敗",	Data:""}
    }
    // ボディを再エンコード（コンパクト化）
    bodyBytes, err := json.Marshal(bodyObj)
    if err != nil {
       return RetParam{Ret: -1, Message:"body のエンコード失敗",	Data:""}
    }
    // リクエスト生成
    req, err := http.NewRequest(http.MethodPost, cfg.URL, bytes.NewReader(bodyBytes))
    if err != nil {
       return RetParam{Ret: -1, Message:"リクエスト生成失敗",	Data:""}
    }
    // Content-Type を設定（ユーザー指定があれば上書き可）
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    client := &http.Client{
        Timeout: time.Duration(HttpTimeout) * time.Second,
    }
    // 送信
    resp, err := client.Do(req)
    if err != nil {
       return RetParam{Ret: -1, Message:"リクエスト送信失敗",	Data:""}
    }
    defer resp.Body.Close()
    // レスポンス読み取り
    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
       return RetParam{Ret: -1, Message:"レスポンス読み取り失敗",	Data:""}
    }
    // 出力
    fmt.Printf("Status: %s\n", resp.Status)
    fmt.Println("Response Headers:")
    for k, vals := range resp.Header {
        for _, v := range vals {
            fmt.Printf("  %s: %s\n", k, v)
        }
    }
    fmt.Println("Response Body:")
    fmt.Println(string(respBody))
    // 2xx 以外はエラー扱い
    if resp.StatusCode < 200 || resp.StatusCode >= 300 {
       return RetParam{Ret: -1, Message:"HTTPステータス異常",	Data:""}
    }
    return RetParam{Ret: 1, Message:"",	Data: string(respBody)}
}

func Add(r *web.Request) *web.Response {
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Error loading .env file")
        return web.Fail(err)
	}    
    fmt.Printf("# Add-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    user, err := r.JSON[NewPost]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("Email=%s\n", user.Email)
    fmt.Printf("Password=%s\n", user.Password)
    fmt.Printf("Name=%s\n", user.Name)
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
	apiUrl := os.Getenv("API_URL")
    fmt.Printf("hash=%s\n", hash)
    apiPath := apiUrl + "/api/user_get"  
    fmt.Printf("apiPath=%s\n", apiPath)  
    bodyStr := fmt.Sprintf(`{"email": "%s", "password":"%s"}`, email, user.Password)
    var cfg = Config{
        URL: apiPath,
        Body: bodyStr,
    } 
    retSend := postSend(cfg)
    fmt.Printf("ret=%v \n", retSend.Ret)
    fmt.Printf("Message=%v \n", retSend.Message)
    fmt.Printf("Data=%v \n", retSend.Data)
    if(retSend.Ret < 0){
        fmt.Printf("error, ret=%v , msg=%v \n", retSend.Ret, retSend.Message)
        outData = OutputRes{Ret: -1, Message: "error, email or password", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }    
    //return web.Fail(err)
    apiPath = apiUrl + "/api/update"
    fmt.Printf("apiPath=%s\n", apiPath)
    sql_insert := fmt.Sprintf(`INSERT INTO user (name, email, password) VALUES ('%s', '%s', '%s')`, user.Name , email, hash)
    fmt.Printf("sql_insert=%s\n", sql_insert)
    bodyStr = fmt.Sprintf(`{"table": "temp", "sql":"%s"}`, sql_insert)
    fmt.Printf("bodyStr=%s\n", bodyStr)
    cfg = Config{
        URL: apiPath,
        Body: bodyStr,
    }    
    retSend = postSend(cfg)
    fmt.Printf("ret=%v \n", retSend.Ret)
    if(retSend.Ret < 0){
        fmt.Printf("error, ret=%v , msg=%v \n", retSend.Ret, retSend.Message)
        outData = OutputRes{Ret: -1, Message: "server error", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func Login(r *web.Request) *web.Response {
    fmt.Printf("# Login-start \n")
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Error loading .env file")
        return web.Fail(err)
	}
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
    type SendPost struct {
        Email   int64  `json:"email"`
        Password string `json:"password"`
    }
	apiUrl := os.Getenv("API_URL")
    apiPath := apiUrl + "/api/user_get_one"  
    fmt.Printf("apiPath=%s\n", apiPath)  
    bodyStr := fmt.Sprintf(`{"email": "%s", "password":"%s"}`, email, user.Password)
    var cfg = Config{
        URL: apiPath,
        Body: bodyStr,
    } 
    retSend := postSend(cfg)
    fmt.Printf("ret=%v \n", retSend.Ret)
    fmt.Printf("Data=%v \n", retSend.Data)
    if(retSend.Ret < 0){
        fmt.Printf("error, ret=%v , msg=%v \n", retSend.Ret, retSend.Message)
        outData = OutputRes{Ret: -1, Message: "server error", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    type UserReceive struct {
        Ret    int64  `json:"ret"`
        DbPass string `json:"db_pass"`
        Id    int64  `json:"id"`
    }    
	raw := []byte(retSend.Data)
	var userOne UserReceive
	if err := json.Unmarshal(raw, &userOne); err != nil {
        fmt.Printf("error, UserReceive Unmarshal \n")
        return web.Fail(err)
	}
	fmt.Printf("DbPass=%v \n", userOne.DbPass)
	fmt.Printf("Id=%v \n", userOne.Id)
    
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    if bcrypt.CompareHashAndPassword([]byte(userOne.DbPass), []byte(user.Password)) != nil {
        outData = OutputRes{Ret: -1, Message: "error , email OR password NG", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error , email OR password NG", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
    }
    fmt.Printf("auth.OK \n")
    outParam := fmt.Sprintf(`{"uid": %d}`, userOne.Id)
    outData = OutputRes{Ret: 1, Message: "", Data: string(outParam)}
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

func LoginVerify(r *web.Request) *web.Response {
    fmt.Printf("# Login-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    user, err := r.JSON[VerifyReq]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("Email=%s\n", user.Email)
    fmt.Printf("Code=%v\n", user.Code)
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

    type OtpSummary struct {
        CodeHash       string  `json:"code_hash"`
        ExpiresAtNum   int64 `json:"expires_at_num"`
    }    
    var sql string = `SELECT code_hash, expires_at_num, attempts 
    FROM otps WHERE
    user_id= ? `

    fmt.Printf("#sql %v \n" , sql)
    opts, err := db.Select[OtpSummary](
        r, sql , user_id)
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("\n opts.len=%v\n", len(opts))
    var code_hash string
    var expires_at_num int64  
    if len(opts) > 0 {
        opt_row := opts[0]
        code_hash = opt_row.CodeHash 
        expires_at_num = opt_row.ExpiresAtNum
    }
    now := time.Now()
    sec := now.Unix()         // 秒（int64）  
    fmt.Printf("\n code_hash=%v\n", code_hash)
    fmt.Printf("\n expires_at_num=%v\n", expires_at_num)
    fmt.Printf("\n sec=%v\n", sec)
    if expires_at_num < sec {
        outData = OutputRes{Ret: -1, Message: "error , expires_at_num = NG", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error , expires_at_num = NG", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})        
    }
    if code_hash != user.Code {
        outData = OutputRes{Ret: -1, Message: "error , Code = NG", Data: ""}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("error , Code = NG", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})  
    }
    //delete-OPT
    fmt.Println("#delete_opts \n")
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, "DELETE FROM otps WHERE user_id = ?", user_id)
            if err != nil {
                return err
            }
            return err
        },
    )
    if err != nil {
        fmt.Println("error , DELETE opts", err)
        return web.Fail(err)
    }    

    //return web.JSON(map[string]string{"data": ""})
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}
