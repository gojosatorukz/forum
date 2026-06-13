package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"forum/internal/models"
	"forum/internal/repository"
)

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
var passwordRe = regexp.MustCompile(`^[a-zA-Z0-9!@#$%^&*()\-_=+\[\]{};:'",.<>/?\\|` + "`" + `]+$`)

type Env struct {
	Users     models.UserRepository
	Posts     models.PostRepository
	Reactions models.ReactionRepository
	Comments  models.CommentRepository
	Templates *TemplateCache
}

type contextKey string

const userKey contextKey = "user"

const cookieAge int = 60 * 60 * 24 * 7

// renderError writes an error page with the given HTTP status code.
func (env *Env) renderError(w http.ResponseWriter, r *http.Request, code int, message string) {
	user, _ := r.Context().Value(userKey).(*models.User)
	w.WriteHeader(code)
	if err := env.Templates.Error.ExecuteTemplate(w, "base", ErrorData{
		User:    user,
		Code:    code,
		Message: message,
	}); err != nil {
		log.Println("renderError: template execute:", err)
	}
}

// currentUser extracts the user from context (may be nil for guests).
func currentUser(r *http.Request) *models.User {
	user, _ := r.Context().Value(userKey).(*models.User)
	return user
}

// ── Middleware ────────────────────────────────────────────────────────────────

func (env *Env) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := env.userFromRequest(r)
		if user == nil {
			http.SetCookie(w, getDefaultCookie("session_token", "", -1))
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), userKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// userFromRequest returns the authenticated user from the session cookie, or nil.
func (env *Env) userFromRequest(r *http.Request) *models.User {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return nil
	}
	user, err := env.Users.GetUserByCookie(r.Context(), cookie.Value)
	if err != nil {
		return nil
	}
	return user
}

// GuestOnlyMiddleware redirects authenticated users away (e.g. from /login, /register).
func (env *Env) GuestOnlyMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if env.userFromRequest(r) != nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	}
}

// GuestMiddleware loads the user into context if logged in, then always calls next.
func (env *Env) GuestMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if user := env.userFromRequest(r); user != nil {
			r = r.WithContext(context.WithValue(r.Context(), userKey, user))
		}
		next.ServeHTTP(w, r)
	}
}

// ── Home ──────────────────────────────────────────────────────────────────────

func (env *Env) HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		env.renderError(w, r, http.StatusNotFound, "Page not found")
		return
	}

	user := currentUser(r)
	userId := 0
	if user != nil {
		userId = user.Id
	}

	categoryParams := r.URL.Query()["category"]
	categoryIDs := []int{}
	for _, v := range categoryParams {
		id, err := strconv.Atoi(v)
		if err != nil {
			continue
		}
		categoryIDs = append(categoryIDs, id)
	}

	filter := r.URL.Query().Get("filter")
	if (filter == "liked" || filter == "created") && userId == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	posts, total, err := env.Posts.GetAll(r.Context(), filter, userId, categoryIDs, page)
	if err != nil {
		log.Println("HandleHome GetAll:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not load posts")
		return
	}

	categories, err := env.Posts.GetCategories(r.Context())
	if err != nil {
		log.Println("HandleHome GetCategories:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not load categories")
		return
	}

	activeCategories := map[int]bool{}
	for _, id := range categoryIDs {
		activeCategories[id] = true
	}

	totalPages := total / 10
	if total%10 != 0 {
		totalPages++
	}
	if totalPages < 1 {
		totalPages = 1
	}

	q := r.URL.Query()
	q.Del("page")
	var baseURL string
	if q.Encode() == "" {
		baseURL = "/?page="
	} else {
		baseURL = "/?" + q.Encode() + "&page="
	}

	if err := env.Templates.Home.ExecuteTemplate(w, "base", HomeData{
		User:             user,
		Posts:            posts,
		Categories:       categories,
		Filter:           filter,
		ActiveCategories: activeCategories,
		Page:             page,
		TotalPages:       totalPages,
		BaseURL:          baseURL,
	}); err != nil {
		log.Println("HandleHome template:", err)
	}
}

// ── Post CRUD ─────────────────────────────────────────────────────────────────

func (env *Env) HandleCreatePostView(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	categories, err := env.Posts.GetCategories(r.Context())
	if err != nil {
		log.Println("HandlePostView GetCategories:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not load categories")
		return
	}

	if err := env.Templates.CreatePost.ExecuteTemplate(w, "base", CreatePostData{
		User:       user,
		Categories: categories,
	}); err != nil {
		log.Println("HandlePostView template:", err)
	}
}

func (env *Env) HandlePostProcess(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	if err := r.ParseForm(); err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Bad request")
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))

	if title == "" || content == "" || len([]rune(title)) > 200 || len([]rune(content)) > 10000 {
		categories, _ := env.Posts.GetCategories(r.Context())
		w.WriteHeader(http.StatusBadRequest)
		env.Templates.CreatePost.ExecuteTemplate(w, "base", CreatePostData{
			User:       user,
			Categories: categories,
		})
		return
	}

	categoryStrs := r.Form["category_ids"]
	categoryIDs := []int{}
	for _, s := range categoryStrs {
		id, err := strconv.Atoi(s)
		if err != nil {
			continue
		}
		categoryIDs = append(categoryIDs, id)
	}

	postId, err := env.Posts.Create(r.Context(), title, content, user.Id, categoryIDs)
	if err != nil {
		log.Println("HandlePostProcess Create:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not create post")
		return
	}

	http.Redirect(w, r, "/posts/"+strconv.Itoa(postId), http.StatusSeeOther)
}

func (env *Env) HandlePostById(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("id")
	id, err := strconv.Atoi(sid)
	if err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Invalid post ID")
		return
	}

	post, err := env.Posts.GetByID(r.Context(), id)
	if err != nil {
		log.Println("HandlePostById GetByID:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not load post")
		return
	}
	if post == nil {
		env.renderError(w, r, http.StatusNotFound, "Post not found")
		return
	}

	user := currentUser(r)
	userId := 0
	if user != nil {
		userId = user.Id
		vote, err := env.Reactions.GetUserPostVote(r.Context(), post.Id, userId)
		if err == nil {
			post.UserVote = vote
		}
	}

	comments, err := env.Comments.GetByPostID(r.Context(), post.Id, userId)
	if err != nil {
		log.Println("HandlePostById GetByPostID:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not load comments")
		return
	}

	if err := env.Templates.Post.ExecuteTemplate(w, "base", PostData{
		User:     user,
		Post:     post,
		Comments: comments,
	}); err != nil {
		log.Println("HandlePostById template:", err)
	}
}

// ── Delete ────────────────────────────────────────────────────────────────────

func (env *Env) HandlePostDelete(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	postId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Invalid post ID")
		return
	}

	if err := env.Posts.Delete(r.Context(), postId, user.Id); err != nil {
		log.Println("HandlePostDelete:", err)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			env.renderError(w, r, http.StatusNotFound, "Post not found")
		case errors.Is(err, repository.ErrForbidden):
			env.renderError(w, r, http.StatusForbidden, "You can't delete someone else's post")
		default:
			env.renderError(w, r, http.StatusInternalServerError, "Could not delete post")
		}
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (env *Env) HandleCommentDelete(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	commentId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Invalid comment ID")
		return
	}

	if err := env.Comments.Delete(r.Context(), commentId, user.Id); err != nil {
		log.Println("HandleCommentDelete:", err)
		switch {
		case errors.Is(err, repository.ErrNotFound):
			env.renderError(w, r, http.StatusNotFound, "Comment not found")
		case errors.Is(err, repository.ErrForbidden):
			env.renderError(w, r, http.StatusForbidden, "You can't delete someone else's comment")
		default:
			env.renderError(w, r, http.StatusInternalServerError, "Could not delete comment")
		}
		return
	}

	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}

// ── Reactions ─────────────────────────────────────────────────────────────────

func (env *Env) HandlePostReaction(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	postId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Invalid post ID")
		return
	}

	vote, err := strconv.Atoi(r.FormValue("vote"))
	if err != nil || (vote != 1 && vote != -1) {
		env.renderError(w, r, http.StatusBadRequest, "Invalid vote value")
		return
	}

	if err = env.Reactions.SetPostReaction(r.Context(), postId, user.Id, vote); err != nil {
		log.Println("HandlePostReaction:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not save reaction")
		return
	}

	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}

func (env *Env) HandleCommentReaction(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	commentId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Invalid comment ID")
		return
	}

	vote, err := strconv.Atoi(r.FormValue("vote"))
	if err != nil || (vote != 1 && vote != -1) {
		env.renderError(w, r, http.StatusBadRequest, "Invalid vote value")
		return
	}

	if err = env.Reactions.SetCommentReaction(r.Context(), commentId, user.Id, vote); err != nil {
		log.Println("HandleCommentReaction:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not save reaction")
		return
	}

	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}

// ── Comments ──────────────────────────────────────────────────────────────────

func (env *Env) HandleCommentCreate(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)

	postId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Invalid post ID")
		return
	}

	if err := r.ParseForm(); err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Bad request")
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" || len([]rune(content)) > 2000 {
		http.Redirect(w, r, "/posts/"+strconv.Itoa(postId), http.StatusSeeOther)
		return
	}

	if err := env.Comments.Create(r.Context(), content, user.Id, postId); err != nil {
		log.Println("HandleCommentCreate:", err)
		env.renderError(w, r, http.StatusInternalServerError, "Could not save comment")
		return
	}

	http.Redirect(w, r, "/posts/"+strconv.Itoa(postId), http.StatusSeeOther)
}

// ── Auth ──────────────────────────────────────────────────────────────────────

func (env *Env) HandleLoginView(w http.ResponseWriter, r *http.Request) {
	if err := env.Templates.Login.ExecuteTemplate(w, "base", AuthData{}); err != nil {
		log.Println("HandleLoginView template:", err)
	}
}

func (env *Env) HandleLoginProcess(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Bad request")
		return
	}

	identifier := strings.TrimSpace(r.FormValue("identifier"))
	password := r.FormValue("password")

	if identifier == "" || password == "" {
		w.WriteHeader(http.StatusBadRequest)
		env.Templates.Login.ExecuteTemplate(w, "base", AuthData{Error: "Email/username and password are required"})
		return
	}

	_, session, err := env.Users.Login(r.Context(), identifier, password)
	if err != nil || session == nil {
		w.WriteHeader(http.StatusUnauthorized)
		env.Templates.Login.ExecuteTemplate(w, "base", AuthData{Error: "Invalid email or password"})
		return
	}

	http.SetCookie(w, getDefaultCookie("session_token", session.Token, cookieAge))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (env *Env) HandleRegisterView(w http.ResponseWriter, r *http.Request) {
	if err := env.Templates.Register.ExecuteTemplate(w, "base", AuthData{}); err != nil {
		log.Println("HandleRegisterView template:", err)
	}
}

func (env *Env) HandleRegisterProcess(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		env.renderError(w, r, http.StatusBadRequest, "Bad request")
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if username == "" || email == "" || password == "" {
		w.WriteHeader(http.StatusBadRequest)
		env.Templates.Register.ExecuteTemplate(w, "base", AuthData{Error: "All fields are required"})
		return
	}

	if !emailRe.MatchString(email) {
		w.WriteHeader(http.StatusBadRequest)
		env.Templates.Register.ExecuteTemplate(w, "base", AuthData{Error: "Invalid email address"})
		return
	}

	if len(password) < 6 || !passwordRe.MatchString(password) {
		w.WriteHeader(http.StatusBadRequest)
		env.Templates.Register.ExecuteTemplate(w, "base", AuthData{Error: "Password must be at least 6 characters and contain only Latin letters, digits, and symbols"})
		return
	}

	session, err := env.Users.Create(r.Context(), username, email, password)
	if err != nil {
		errMsg := "Registration failed"
		if strings.Contains(err.Error(), "UNIQUE constraint failed: users.email") {
			errMsg = "This email is already registered"
		} else if strings.Contains(err.Error(), "UNIQUE constraint failed: users.username") {
			errMsg = "This username is already taken"
		}
		w.WriteHeader(http.StatusConflict)
		env.Templates.Register.ExecuteTemplate(w, "base", AuthData{Error: errMsg})
		return
	}

	http.SetCookie(w, getDefaultCookie("session_token", session.Token, cookieAge))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (env *Env) HandleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if err = env.Users.DeleteSession(r.Context(), cookie.Value); err != nil {
		log.Println("HandleLogout DeleteSession:", err)
	}

	http.SetCookie(w, getDefaultCookie("session_token", "", -1))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
