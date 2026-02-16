package main

import (
	"log"

	"github.com/jamendieta/gopost-api/config"
	"github.com/jamendieta/gopost-api/database"
	"github.com/jamendieta/gopost-api/handlers"
	"github.com/jamendieta/gopost-api/middleware"
	"github.com/jamendieta/gopost-api/repositories"
	"github.com/jamendieta/gopost-api/server"
	"github.com/jamendieta/gopost-api/services"
)

// func hola(w http.ResponseWriter, r *http.Request) {
// 	name := r.PathValue("name")
// 	age := r.PathValue("age")

// 	// name := r.URL.Query().Get("name")
// 	// age := r.URL.Query().Get("age")  /info?name=Jimmy&age=30

// 	datos := map[string]string{
// 		"message": fmt.Sprintf("Hola %s, tienes %s años", name, age),
// 		"status":  "success",
// 	}
// 	fmt.Fprintln(w, "Metodo http utilizado:", r.Method)
// 	fmt.Fprintln(w, "ruta:", r.URL.Path)
// 	fmt.Fprintln(w, "Host:", r.Host)
// 	fmt.Fprintln(w, "User-Agent:", r.UserAgent())

// 	// w.Header().Set("Content-type", "text/plain; charset=utf-8")
// 	// w.WriteHeader(http.StatusOK)
// 	// w.Write([]byte("<h1>Hola Jimmy</h1>"))

// 	w.Header().Set("Content-type", "application/json; charset=utf-8")
// 	w.WriteHeader(http.StatusOK)

// 	err := json.NewEncoder(w).Encode(datos)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// 	//w.Write([]byte("{\"message\": \"Hola Jimmy\"}"))

// }

// func health(w http.ResponseWriter, r *http.Request) {
// 	w.WriteHeader(http.StatusOK)
// 	w.Write([]byte("OK"))
// }

func health(c *server.Context) {
	c.Send("Servidor corriendo")
}
func main() {
	// mux := http.NewServeMux()
	// //mux.HandleFunc("GET /hola/{name}/{age}", hola)

	// mux.HandleFunc("GET /health", health)

	// mux.HandleFunc("GET /posts", handlers.GetPosts)
	// mux.HandleFunc("POST /posts", handlers.CreatePost)
	// mux.HandleFunc("GET /posts/{id}", handlers.GetPostById)
	// mux.HandleFunc("PUT /posts/{id}", handlers.UpdatePost)
	// mux.HandleFunc("DELETE /posts/{id}", handlers.DeletePost)
	// //http.HandleFunc("/hola", hola)

	// fmt.Println("Starting server on :8080")
	// http.ListenAndServe(":8080", mux)

	config := config.LoadConfig()

	dbErr := database.ConnectDB(config.DatabaseURL)
	if dbErr != nil {
		log.Fatal("Error connecting to database: ", dbErr)
	}
	log.Println("Connected to database successfully")

	defer database.CloseDB()

	userRepo := repositories.NewUserRepository(database.DB)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	postRepo := repositories.NewPostRepository(database.DB)
	postService := services.NewPostService(postRepo)
	postHandler := handlers.NewPostHandler(postService)

	app := server.NewApp()

	app.Get("/health", health)
	app.Post("/signup", userHandler.SignUpHandler)
	app.Post("/login", userHandler.LoginHandler)
	app.Get("/users/me", middleware.AuthMiddleware(userHandler.GetProfileHandler))
	app.Get("/posts", postHandler.GetPostsHandler)
	app.Post("/posts", postHandler.CreatePostHandler)
	app.Get("/posts/{id}", postHandler.GetPostByIDHandler)
	app.Put("/posts/{id}", postHandler.UpdatePostHandler)
	app.Delete("/posts/{id}", postHandler.DeletePostHandler)

	if err := app.RunServer(config.Port); err != nil {
		log.Fatal("Error starting server: ", err)
	}

	// userRepo := repositories.NewUserRepository(database.DB)

	// user := models.User{
	// 	Username: "Jimmy Mendieta",
	// 	Email:    "jimmy@jimmy.com",
	// 	Password: "123456",
	// }

	// user, err := userRepo.GetById(context.Background(), 1)
	// if err != nil {
	// 	log.Fatal("Error getting user by id: ", err)
	// }
	// log.Printf("User retrieved: %+v", user)

	// userByEmail, err := userRepo.GetByEmail(context.Background(), "jimmy@jimmy.com")
	// if err != nil {
	// 	log.Fatal("Error getting user by email: ", err)
	// }
	// log.Printf("User retrieved by email: %+v", userByEmail)

	// exists, err := userRepo.ExistsByEmail(context.Background(), "jimmy@jimmy.com")
	// if err != nil {
	// 	log.Fatal("Error checking if user exists by email: ", err)
	// }
	// log.Printf("User exists by email: %t", exists)

	// postRepo := repositories.NewPostRepository(database.DB)

	// post := &models.Post{
	// 	Title:   "My First Post",
	// 	Content: "This is the content of my first post.",
	// 	UserID:  user.ID,
	// }
	// err = postRepo.Create(context.Background(), post)
	// if err != nil {
	// 	log.Fatal("Error creating post: ", err)
	// }
	// log.Printf("Post created with ID: %d", post.ID)

	// posts, err := postRepo.FindAll(context.Background())
	// if err != nil {
	// 	log.Fatal("Error finding all posts: ", err)
	// }
	// log.Printf("Found posts: %+v", posts)

	// postsByUser, err := postRepo.FindByUserID(context.Background(), user.ID)
	// if err != nil {
	// 	log.Fatal("Error finding posts by user ID: ", err)
	// }
	// log.Printf("Found posts by user ID %d: %+v", user.ID, postsByUser)

	// err := userRepo.Create(context.Background(), &user)
	// if err != nil {
	// 	log.Fatal("Error creating user: ", err)
	// }

	// fmt.Printf("User created with ID: %d\n", user.ID)

	// app := server.NewApp()

	// app.Get("/health", health)
	// app.Get("/posts", handlers.GetPosts)
	// app.Post("/posts", handlers.CreatePost)
	// app.Get("/posts/{id}", handlers.GetPostById)
	// app.Put("/posts/{id}", handlers.UpdatePost)
	// app.Delete("/posts/{id}", handlers.DeletePost)

	// err := app.RunServer(config.Port)

	// if err != nil {
	// 	log.Fatal("Error starting server: ", err)
	// }
	// fmt.Printf(config.Port)
}
