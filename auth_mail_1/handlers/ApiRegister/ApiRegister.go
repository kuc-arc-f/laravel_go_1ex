package ApiRegister

import (
    "context"
    "crypto/rand"
    "encoding/json"
    "errors"
    "fmt"
    "log"
    "math/big"
    "net/smtp"
    "os"
    "strings"
    "time"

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
/*
table.ID()
table.String("name")
table.String("email").Unique()
table.Timestamp("email_verified_at").Nullable()
table.String("password_hash")
table.Integer("email_verified").Default(0)
table.RememberToken()
table.Timestamps()
created_at
updated_at
*/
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

func Add(r *web.Request) *web.Response {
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
	// 環境変数から取得（ハードコードは避ける）
	from := os.Getenv("SMTP_USER")         // 例: yourname@gmail.com
	mail_password := os.Getenv("SMTP_PASS") // 16桁のアプリパスワード
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	fmt.Printf("from=%s \n", from);
	fmt.Printf("mail_password=%s \n", mail_password);
	fmt.Printf("email=%s \n", email);
	fmt.Printf("smtpHost=%s \n", smtpHost);
	fmt.Printf("smtpPort=%s \n", smtpPort);
	// メール本文（ヘッダ + ボディ）
	subject := "認証コードのお知らせ"
    var body_str =  otpMailBody(code, int(otpTTL.Minutes()));
	fmt.Printf("body_str=%s \n", body_str);   
	fmt.Printf("subject=%s \n", subject);
	if from == "" || mail_password == "" {
		fmt.Printf("環境変数 SMTP_USER / SMTP_PASS / MAIL_TO を設定してください \n")
	}  
	fmt.Printf("#send_start \n");

	// MIMEヘッダを組み立て
	headers := map[string]string{
		"From":         from,
		"To":           email,
		"Subject":      subject,
		"MIME-Version": "1.0",
		"Content-Type": "text/plain; charset=UTF-8",
	}

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body_str

	// 認証
	auth := smtp.PlainAuth("", from, mail_password, smtpHost)

	// 送信
	err = smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		from,
		[]string{email},
		[]byte(message),
	)
	if err != nil {
		log.Fatalf("送信失敗: %v", err)
        return nil
	}
	log.Println("メール送信成功")         
    //fmt.Printf("Content= %s\n", form.Content)
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}
