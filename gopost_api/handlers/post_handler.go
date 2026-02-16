package handlers

import (
	"net/http"
	"strconv"

	"github.com/jamendieta/gopost-api/models"
	"github.com/jamendieta/gopost-api/server"
	"github.com/jamendieta/gopost-api/services"
)

// type Post struct {
// 	Id      int    `json:"id"`
// 	Title   string `json:"title"`
// 	Content string `json:"content"`
// }

type PostHandler struct {
	postService *services.PostService
}

func NewPostHandler(service *services.PostService) *PostHandler {
	return &PostHandler{postService: service}
}

func (h *PostHandler) GetPostsHandler(c *server.Context) {
	posts, err := h.postService.GetPosts(c.Context())
	if err != nil {
		RespondError(c, NewAppError(http.StatusInternalServerError, "Error fetching posts"))
		return
	}
	c.JSON(http.StatusOK, posts)

	// c.JSON(http.StatusOK, map[string]interface{}{
	// 	"posts": posts,
	// })
}

func (h *PostHandler) CreatePostHandler(c *server.Context) {
	var post models.Post
	err := c.BindJSON(&post)
	if err != nil {
		RespondError(c, NewAppError(http.StatusBadRequest, "Invalid request payload"))
		return
	}
	err = h.postService.CreatePost(c.Context(), &post)
	if err != nil {
		RespondError(c, NewAppError(http.StatusInternalServerError, "Error creating post"))
		return
	}
	c.JSON(http.StatusCreated, post)
}

func (h *PostHandler) GetPostByIDHandler(c *server.Context) {
	idStr := c.Request.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	post, err := h.postService.GetPostByID(c.Context(), uint(id))
	if err != nil {
		RespondError(c, NewAppError(http.StatusNotFound, "Post not found"))
		return
	}
	c.JSON(http.StatusOK, post)
}

func (h *PostHandler) UpdatePostHandler(c *server.Context) {
	idStr := c.Request.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	var post models.Post
	err := c.BindJSON(&post)
	if err != nil {
		RespondError(c, NewAppError(http.StatusBadRequest, "Invalid request payload"))
		return
	}
	post.ID = uint(id)
	err = h.postService.UpdatePost(c.Context(), &post)
	if err != nil {
		RespondError(c, NewAppError(http.StatusInternalServerError, "Error updating post"))
		return
	}
	c.JSON(http.StatusOK, post)
}

func (h *PostHandler) DeletePostHandler(c *server.Context) {
	idStr := c.Request.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	err := h.postService.DeletePost(c.Context(), uint(id))
	if err != nil {
		RespondError(c, NewAppError(http.StatusInternalServerError, "Error deleting post"))
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *PostHandler) GetPostsByUserIDHandler(c *server.Context) {
	userIDStr := c.Request.PathValue("userId")
	userID, _ := strconv.Atoi(userIDStr)
	posts, err := h.postService.GetPostsByUserID(c.Context(), uint(userID))
	if err != nil {
		RespondError(c, NewAppError(http.StatusInternalServerError, "Error fetching posts for user"))
		return
	}
	c.JSON(http.StatusOK, posts)
}

// var posts = []Post{}
// var nextId = 1

// func GetPosts(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	err := json.NewEncoder(w).Encode(posts)
// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// }

// func GetPosts(c *server.Context) {
// 	err := c.JSON(http.StatusOK, posts)
// 	if err != nil {
// 		http.Error(c.RWriter, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// }

//	func CreatePost(w http.ResponseWriter, r *http.Request) {
//		w.Header().Set("Content-Type", "application/json")
//		var post Post
//		err := json.NewDecoder(r.Body).Decode(&post)
//		if err != nil {
//			http.Error(w, err.Error(), http.StatusBadRequest)
//			return
//		}
//		post.Id = nextId
//		nextId++
//		posts = append(posts, post)
//		w.WriteHeader(http.StatusCreated)
//		err = json.NewEncoder(w).Encode(post)
//	}
// func CreatePost(c *server.Context) {

// 	var post Post
// 	err := c.BindJSON(&post)
// 	if err != nil {
// 		c.Status(http.StatusBadRequest)
// 		return
// 	}
// 	post.Id = nextId
// 	nextId++
// 	posts = append(posts, post)
// 	c.Status(http.StatusCreated)
// 	err = c.JSON(http.StatusCreated, post)
// 	if err != nil {
// 		http.Error(c.RWriter, err.Error(), http.StatusInternalServerError)
// 		return
// 	}
// }

// func GetPostById(w http.ResponseWriter, r *http.Request) {

// 	idStr := r.PathValue("id")
// 	id, _ := strconv.Atoi(idStr)
// 	for _, post := range posts {
// 		if post.Id == id {
// 			json.NewEncoder(w).Encode(post)
// 			return
// 		}
// 	}

// 	http.Error(w, "Post not found", http.StatusNotFound)
// }

// func DeletePost(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	idStr := r.PathValue("id")
// 	id, _ := strconv.Atoi(idStr)
// 	for i, post := range posts {
// 		if post.Id == id {
// 			posts = append(posts[:i], posts[i+1:]...)
// 			w.WriteHeader(http.StatusNoContent)
// 			return
// 		}
// 	}
// 	http.Error(w, "Post not found", http.StatusNotFound)
// }

// func UpdatePost(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")
// 	idStr := r.PathValue("id")
// 	id, _ := strconv.Atoi(idStr)
// 	for i, post := range posts {
// 		if post.Id == id {
// 			var updatedPost Post
// 			err := json.NewDecoder(r.Body).Decode(&updatedPost)
// 			if err != nil {
// 				http.Error(w, err.Error(), http.StatusBadRequest)
// 				return
// 			}

// 			updatedPost.Id = id
// 			posts[i] = updatedPost
// 			json.NewEncoder(w).Encode(updatedPost)
// 			return
// 		}
// 	}
// 	http.Error(w, "Post not found", http.StatusNotFound)
// }

// func GetPostById(c *server.Context) {

// 	idStr := c.Request.PathValue("id")
// 	id, _ := strconv.Atoi(idStr)
// 	for _, post := range posts {
// 		if post.Id == id {
// 			err := c.JSON(http.StatusOK, post)
// 			if err != nil {
// 				http.Error(c.RWriter, err.Error(), http.StatusInternalServerError)
// 			}
// 			return
// 		}
// 	}

// 	http.Error(c.RWriter, "Post not found", http.StatusNotFound)
// }

// func DeletePost(c *server.Context) {
// 	idStr := c.Request.PathValue("id")
// 	id, _ := strconv.Atoi(idStr)
// 	for i, post := range posts {
// 		if post.Id == id {
// 			posts = append(posts[:i], posts[i+1:]...)
// 			c.Status(http.StatusNoContent)
// 			return
// 		}
// 	}
// 	http.Error(c.RWriter, "Post not found", http.StatusNotFound)
// }

// func UpdatePost(c *server.Context) {
// 	idStr := c.Request.PathValue("id")
// 	id, _ := strconv.Atoi(idStr)
// 	for i, post := range posts {
// 		if post.Id == id {
// 			var updatedPost Post
// 			err := c.BindJSON(&updatedPost)
// 			if err != nil {
// 				c.Status(http.StatusBadRequest)
// 				return
// 			}

// 			updatedPost.Id = id
// 			posts[i] = updatedPost
// 			err = c.JSON(http.StatusOK, updatedPost)
// 			if err != nil {
// 				http.Error(c.RWriter, err.Error(), http.StatusInternalServerError)
// 			}
// 			return
// 		}
// 	}
// 	http.Error(c.RWriter, "Post not found", http.StatusNotFound)
// }
