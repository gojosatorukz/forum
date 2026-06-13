package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forum/internal/handlers"
	"forum/internal/repository"

	database "forum/internal/db"
)

func main() {
	db, err := database.Open("forum.db")
	if err != nil {
		log.Fatalln("InitDB:", err)
	}
	defer db.Close()

	templates, err := handlers.LoadTemplates("ui/html")
	if err != nil {
		log.Fatalln("LoadTemplates:", err)
	}

	userRepo := &repository.UserRepo{DB: db}
	postRepo := &repository.PostRepo{DB: db}
	reactionRepo := &repository.ReactionRepo{DB: db}
	commentRepo := &repository.CommentRepo{DB: db}

	env := handlers.Env{
		Users:     userRepo,
		Posts:     postRepo,
		Reactions: reactionRepo,
		Comments:  commentRepo,
		Templates: templates,
	}

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("ui/static"))))

	mux.HandleFunc("GET /", env.GuestMiddleware(env.HandleHome))
	mux.HandleFunc("GET /posts/create", env.AuthMiddleware(env.HandleCreatePostView))
	mux.HandleFunc("POST /posts/create", env.AuthMiddleware(env.HandlePostProcess))
	mux.HandleFunc("GET /posts/{id}", env.GuestMiddleware(env.HandlePostById))
	mux.HandleFunc("POST /posts/{id}/delete", env.AuthMiddleware(env.HandlePostDelete))
	mux.HandleFunc("POST /posts/{id}/reaction", env.AuthMiddleware(env.HandlePostReaction))
	mux.HandleFunc("POST /posts/{id}/comment", env.AuthMiddleware(env.HandleCommentCreate))
	mux.HandleFunc("POST /comments/{id}/delete", env.AuthMiddleware(env.HandleCommentDelete))
	mux.HandleFunc("POST /comments/{id}/reaction", env.AuthMiddleware(env.HandleCommentReaction))
	mux.HandleFunc("GET /login", env.GuestOnlyMiddleware(env.HandleLoginView))
	mux.HandleFunc("POST /login", env.GuestOnlyMiddleware(env.HandleLoginProcess))
	mux.HandleFunc("GET /register", env.GuestOnlyMiddleware(env.HandleRegisterView))
	mux.HandleFunc("POST /register", env.GuestOnlyMiddleware(env.HandleRegisterProcess))
	mux.HandleFunc("POST /logout", env.AuthMiddleware(env.HandleLogout))

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in background goroutine.
	go func() {
		log.Println("Server listening on :3000")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalln("ListenAndServe:", err)
		}
	}()

	// Block until SIGINT or SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server…")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalln("Shutdown:", err)
	}
	log.Println("Server stopped")
}
