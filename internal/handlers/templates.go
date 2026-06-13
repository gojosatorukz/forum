package handlers

import (
	"html/template"
	"path/filepath"

	"forum/internal/models"
)

var templateFuncs = template.FuncMap{
	"minus":    func(a, b int) int { return a - b },
	"plus":     func(a, b int) int { return a + b },
	"paginate": func(total int) []int {
		pages := make([]int, total)
		for i := range pages {
			pages[i] = i + 1
		}
		return pages
	},
}

type TemplateCache struct {
	Home       *template.Template
	Login      *template.Template
	Register   *template.Template
	Post       *template.Template
	CreatePost *template.Template
	Error      *template.Template
}

// Page data structs passed to templates.

type HomeData struct {
	User             *models.User
	Posts            []*models.Post
	Categories       []models.Category
	Filter           string
	ActiveCategories map[int]bool
	Page             int
	TotalPages       int
	BaseURL          string
}

type PostData struct {
	User     *models.User
	Post     *models.Post
	Comments []*models.Comment
}

type AuthData struct {
	User  *models.User
	Error string
}

type CreatePostData struct {
	User       *models.User
	Categories []models.Category
}

type ErrorData struct {
	User    *models.User
	Code    int
	Message string
}

func LoadTemplates(dir string) (*TemplateCache, error) {
	parse := func(page string) (*template.Template, error) {
		return template.New("base").Funcs(templateFuncs).ParseFiles(
			filepath.Join(dir, "base.html"),
			filepath.Join(dir, page),
		)
	}

	home, err := parse("home.html")
	if err != nil {
		return nil, err
	}
	login, err := parse("login.html")
	if err != nil {
		return nil, err
	}
	register, err := parse("register.html")
	if err != nil {
		return nil, err
	}
	post, err := parse("post.html")
	if err != nil {
		return nil, err
	}
	createPost, err := parse("create_post.html")
	if err != nil {
		return nil, err
	}
	errorTmpl, err := parse("error.html")
	if err != nil {
		return nil, err
	}

	return &TemplateCache{
		Home:       home,
		Login:      login,
		Register:   register,
		Post:       post,
		CreatePost: createPost,
		Error:      errorTmpl,
	}, nil
}
