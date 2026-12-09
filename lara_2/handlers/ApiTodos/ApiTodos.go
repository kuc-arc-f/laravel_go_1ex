package ApiTodos

import (
    "context"
	"encoding/json"
	"fmt"
	"time"

	laravel "go.laravel.com"
	//"go.laravel.com/model"
    "go.laravel.com/db"
	"go.laravel.com/task"    
	"go.laravel.com/web"
	//"app/models"
)
type NewPost struct {
    Title string `json:"title"`
    Content  string `json:"content"`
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
type OutputRes struct {
    Ret          int64      `json:ret"`
    Message     string      `json:"message"`
    Data        string      `json:"data"`
}

func Test1(*web.Request) *web.Response {
	return web.JSON(map[string]string{"ApiTest1": laravel.Version})
}

func Add(r *web.Request) *web.Response {
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    form, err := r.Validate[NewPost]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("title= %s\n", form.Title)
    fmt.Printf("Content= %s\n", form.Content)
	err = task.Run(r,
		func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, "INSERT INTO todos (title, content) VALUES (?, ?)", form.Title, form.Content)
            if err != nil {
                return err
            }
			return err
		},
	)
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    return web.JSON(map[string]string{"data": string(json1)})
}

func List(r *web.Request) *web.Response {
    posts, err := db.Table("todos").
        //WhereGt("votes", 100).
        //WhereNotNull("published_at").
        OrderByDesc("id").
        Limit(1000).
        Get[Todo](r)
    if err != nil {
        return web.Fail(err)
    }
    json1, err := json.Marshal(posts)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    fmt.Println(string(json1))		

    return web.JSON(map[string]string{"data": string(json1)})
}

func Delete(r *web.Request) *web.Response {
    var outData = OutputRes{Ret: -1, Message: "", Data: ""}
    form, err := r.Validate[DeleteReq]()
    if err != nil {
        return web.Fail(err)
    }
    fmt.Printf("req.id= %d\n", form.Id)
	var todos int

	err = task.Run(r,
		func(ctx context.Context) (err error) {
			todos, err = db.Table("todos").Count(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
            _, err = db.Exec(ctx, "DELETE FROM todos WHERE id = ?", form.Id)
            if err != nil {
                return err
            }
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}    
    fmt.Printf("todos= %d\n", todos)
    outData = OutputRes{Ret: 1, Message: "", Data: ""}
    json1, err := json.Marshal(outData)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    //fmt.Println(string(json1))		
    return web.JSON(map[string]string{"data": string(json1)})
}
