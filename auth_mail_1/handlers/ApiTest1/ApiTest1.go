package ApiTest1

import (
    "encoding/json"
    "fmt"
    "time"

    laravel "go.laravel.com"
    "go.laravel.com/model"
    //"go.laravel.com/config"
    //"go.laravel.com/routing"
    "go.laravel.com/web"
    "app/models"
)
type NewPost struct {
    Title string `json:"title"`
    Content  string `json:"content"`
}
type Todo struct {
    ID          int64      `json:"id"`
    Title       string     `json:"title"`
    Content     string     `json:"content"`
    CreatedAt *time.Time   `json:"created_at"`
    UpdatedAt *time.Time   `json:"updated_at"`
}

func Test1(*web.Request) *web.Response {
    return web.JSON(map[string]string{"ApiTest1": laravel.Version})
}

func Test2(r *web.Request) *web.Response {
    form, err := r.Validate[NewPost]()
    if err != nil {
        return web.Fail(err)
    }
        fmt.Printf("title= %s\n", form.Title)
    post := models.Todo{Title: form.Title, Content: form.Content}
    if err := model.Create(r, &post); err != nil {
        return web.Fail(err)
    }		
    fmt.Printf("post.title= %s\n", post.Title)
    json1, err := json.Marshal(post)
    if err != nil {
        fmt.Println("encode error:", err)
        return web.Fail(err)
    }
    fmt.Println(string(json1))		

        /*
    todos, err := db.Table("todos").
        OrderByDesc("id").
        Limit(1000).
        Get[Todo](r)
    if err != nil {
        return web.Fail(err)
    }		
        */
    return web.JSON(map[string]string{"data": string(json1)})
}
