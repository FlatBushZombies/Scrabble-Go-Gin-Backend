package main

import (
    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default() // create router with default middleware (logger & recovery)

    r.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "Hello, Scrabble.io!",
        })
    })
	r.GET("/tools/:id", func(c *gin.Context){
		id := c.Param("id")
		c.JSON(200, gin.H{"tool_id": id})
	})

	r.GET("/search", func(c *gin.Context) {
    query := c.Query("q") // query parameter
    c.JSON(200, gin.H{"query": query})
})

    r.Run(":8080") // listen on port 8080
}

func getUsers(c *gin.Context) {
	users := []string{"Alice", "Bob", "Charlie"}
	c.JSON(200, gin.H{"users": users})
}
