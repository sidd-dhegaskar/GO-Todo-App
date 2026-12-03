package main

import(
	"github.com/gin-gonic/gin"
	"log"
	"todo_api/internal/config"
	"todo_api/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
	"todo_api/internal/handlers"
	"todo_api/internal/middleware"

)

func main(){
	var cfg *config.Config
	var err error
	cfg,err = config.Load()
	
	if err!=nil{
		log.Fatal("Unable to load config:", err)
	}
	
	var pool *pgxpool.Pool
	pool, err = database.Connect(cfg.DatabaseURL)

	if err!=nil{
		log.Fatal("Unable to connect to Db:", err)
	}

	defer pool.Close()

	var router *gin.Engine = gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/", func(c *gin.Context){
		c.JSON(200, gin.H{
			//map[string]interface -> map[string]any
			"message":"Todo API is running",
			"status":"success",
			"databse": "connected",
		})
	})
	// Every route in this group requires a valid Bearer token
	todos := router.Group("/todos", middleware.AuthMiddleware(cfg))
	{
		todos.POST("", handlers.CreateTodoHandler(pool))
		todos.GET("", handlers.GetAllTodosHandler(pool))
		todos.GET("/:id", handlers.GetTodoByIDHandler(pool))
		todos.PUT("/:id", handlers.UpdateTodoHandler(pool))
	}

	router.POST("/auth/register", handlers.CreateUserHandler(pool))
	router.POST("/auth/login", handlers.LoginHandler(pool,cfg))

	router.Run(":"+ cfg.Port)
}