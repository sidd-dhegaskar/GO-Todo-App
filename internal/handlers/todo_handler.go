package handlers

import(
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5"
	"github.com/gin-gonic/gin"
	"net/http"
	"todo_api/internal/repository"
	"strconv"
)

type CreateTodoInput struct{
	Title string `json:"title" binding:"required"`
	Completed bool `json:"completed"`
}

type UpdateTodoInput struct{
	Title *string `json:"title"`
	// &true ----> set completed as true
	// &false ----> set completed as false
	// nil ----> did not set "completed" ---> keep existing value
	Completed *bool `json:"completed"`
}

func CreateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		// Set by AuthMiddleware after the JWT is verified
		userID := c.GetString("user_id")
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		var input CreateTodoInput

		if err:= c.ShouldBindJSON(&input); err!=nil{
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		todo, err:= repository.CreateTodo(pool, userID, input.Title, input.Completed)

		if err!=nil{
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, todo)
	}
}

func GetAllTodosHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		userID := c.GetString("user_id")
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		todos,err :=repository.GetAllTodos(pool, userID)

		if err !=nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, todos)
	}
}

func GetTodoByIDHandler(pool *pgxpool.Pool) gin.HandlerFunc{
	return func(c *gin.Context){
		userID := c.GetString("user_id")
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		idstr:= c.Param("id")
		id, err:= strconv.Atoi(idstr)
		if err!= nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":"Invalid todo ID"})
			return
		}
		todo, err := repository.GetTodoByID(pool, userID, id)
		if err != nil{
			if err==pgx.ErrNoRows{
				c.JSON(http.StatusNotFound, gin.H{"error":"Todo not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, todo)
	}
}

func UpdateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Todo Id"})
			return
		}

		var input UpdateTodoInput

		if err := c.ShouldBindJSON(&input); err != nil { //adding & so that we know where to write the values
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if input.Title == nil && input.Completed == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Provide minimum of 1 field"})
			return
		}

		if input.Title != nil && *input.Title == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Title cannot be empty"})
			return
		}

		todo, err := repository.UpdateTodo(pool, userID, id, input.Title, input.Completed)

		if err != nil {
			if err == pgx.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, todo)
	}
}
