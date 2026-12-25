package ApiChatThread

import (
    "bytes"
    //"context"
    //"crypto/rand"
    "encoding/json"
    "errors"
    "fmt"
    //"math/big"
    "io"
    "net/http"
    "os"
    "strings"
    "time"

    "github.com/joho/godotenv"
    //laravel "go.laravel.com"
    "go.laravel.com/web"
)

type NewPost struct {
    ChatId     int64 `json:"chat_id"`
    UserId     int64 `json:"user_id"`
    ChatPostId   int64 `json:"chat_post_id"`
    Body         string `json:"body"`
}
type ListPost struct {
    ChatPostId   int64 `json:"chat_post_id"`
}

type DeleteReq struct {
    Id int64 `json:"id"`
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
    fmt.Printf("# Add-start \n")
    err := godotenv.Load()
    if err != nil {
        fmt.Printf("Error loading .env file")
        return web.Fail(err)
    }     
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    req, err := r.JSON[NewPost]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("body=%s\n", req.Body)
	apiUrl := os.Getenv("API_URL")
    apiPath := apiUrl + "/api/update"
    fmt.Printf("apiPath=%s\n", apiPath)
    sql_insert := fmt.Sprintf(`INSERT INTO thread (chat_id, user_id , chat_post_id, body) VALUES (%d, %d, %d, '%s')`,
    req.ChatId, req.UserId, req.ChatPostId,req.Body)
    fmt.Printf("sql_insert=%s\n", sql_insert)
    bodyStr := fmt.Sprintf(`{"table": "temp", "sql":"%s"}`, sql_insert)
    fmt.Printf("bodyStr=%s\n", bodyStr)
    
    var cfg = Config{
        URL: apiPath,
        Body: bodyStr,
    } 
    retSend := postSend(cfg)
    fmt.Printf("ret=%v \n", retSend.Ret)
    fmt.Printf("Data=%v \n", retSend.Data)
    if(retSend.Ret < 0){
        fmt.Printf("error, ret=%v , msg=%v \n", retSend.Ret, retSend.Message)
        outData = OutputRes{Ret: -1, Message: "server error", Data: retSend.Data}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    outData = OutputRes{Ret: 1, Message: "", Data: retSend.Data}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func List(r *web.Request) *web.Response {
    err := godotenv.Load()
    if err != nil {
        fmt.Printf("Error loading .env file")
        return web.Fail(err)
    }    
    fmt.Printf("# List-start \n")
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    req, err := r.JSON[ListPost]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("ChatPostId=%v\n", req.ChatPostId)

    apiUrl := os.Getenv("API_URL")
    apiPath := apiUrl + "/api/chat_thread_list"  
    fmt.Printf("apiPath=%s\n", apiPath)      
    bodyStr := fmt.Sprintf(`{"chat_post_id": %d}`, req.ChatPostId)
    fmt.Printf("bodyStr=%v\n", bodyStr)
    var cfg = Config{
        URL: apiPath,
        Body: bodyStr,
    } 
    retSend := postSend(cfg)
    fmt.Printf("ret=%v \n", retSend.Ret)
    fmt.Printf("Data=%v \n", retSend.Data)
    if(retSend.Ret < 0){
        fmt.Printf("error, ret=%v , msg=%v \n", retSend.Ret, retSend.Message)
        outData = OutputRes{Ret: -1, Message: "server error", Data: retSend.Data}
        json1, err := json.Marshal(outData)
        if err != nil {
            fmt.Println("server error", err)
            return web.Fail(err)
        }
        return web.JSON(map[string]string{"data": string(json1)})         
    }
    outData = OutputRes{Ret: 1, Message: "", Data: retSend.Data}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func Delete(r *web.Request) *web.Response {
    fmt.Printf("# Delete-start \n")
    err := godotenv.Load()
    if err != nil {
        fmt.Printf("Error loading .env file")
        return web.Fail(err)
    }      
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    req, err := r.JSON[DeleteReq]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("id=%v\n", req.Id)
	apiUrl := os.Getenv("API_URL")
    apiPath := apiUrl + "/api/update"
    fmt.Printf("apiPath=%s\n", apiPath)
    sql_insert := fmt.Sprintf(`DELETE FROM thread WHERE id =%d`,
    req.Id)
    fmt.Printf("sql_insert=%s\n", sql_insert)
    bodyStr := fmt.Sprintf(`{"table": "thread", "sql":"%s"}`, sql_insert)
    fmt.Printf("bodyStr=%s\n", bodyStr)
    var cfg = Config{
        URL: apiPath,
        Body: bodyStr,
    }   
    retSend := postSend(cfg)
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

/*
    err = task.Run(r,
        func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, 
            `DELETE FROM threads 
            WHERE
            id = ?`, 
            req.Id)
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
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
*/

}

