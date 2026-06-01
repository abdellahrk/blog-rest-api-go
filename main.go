package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	// "strconv"
	"blog/db"
	"blog/entity"
	"blog/repository"
	"blog/service"
	"fmt"
)

func main() {
	fmt.Println("APP STARTED")

	db := db.Connect()
	repo := repository.InitializeDB(db)
	blogService := service.InitializeService(repo)

	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.IndentedJSON(http.StatusOK, gin.H{"message": "Welcome to the blog!"})
	})

	router.GET("/test", func(c *gin.Context) {
		result, err := blogService.QueryAnyOne()
		if err != nil {
			c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.IndentedJSON(http.StatusOK, result)
	})

	// router.GET("/posts", getBlogPosts)
	router.GET("/posts/:id", getBlogById(blogService))
	router.POST("/posts", func(c *gin.Context) {
		// postBlogPost(c)
		blogService.CreateBlog(getPosts[0])
		blogService.CreateBlog(getPosts[1])
		blogService.CreateBlog(getPosts[2])
	})

	router.GET("/hello", func(c *gin.Context) {
		c.IndentedJSON(http.StatusOK, gin.H{"message": "Hello, World!"})
	})

	router.Run(":8080")
}

// func getBlogPosts(c *gin.Context) {
// 	c.IndentedJSON(http.StatusOK, getPosts)
// }

func postBlogPost(c *gin.Context) {
	var newPost entity.Blog
	if err := c.BindJSON(&newPost); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	getPosts = append(getPosts, newPost)
	c.IndentedJSON(http.StatusCreated, newPost)
}


func getBlogById(c *gin.Context, blogService *service.BlogService) {
	idString := c.Param("id")
	id, err := strconv.ParseUint(idString, 10, 64)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	blog, err := blogService.FindById(uint(id))
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "post not found"})
		return
	}
	c.IndentedJSON(http.StatusOK, blog)
}
