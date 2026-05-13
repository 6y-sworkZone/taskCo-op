package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"unique;not null" json:"username"`
	Password  string    `gorm:"not null" json:"-"`
	Role      string    `gorm:"default:member" json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"not null" json:"title"`
	Description string    `json:"description"`
	Status      string    `gorm:"default:pending" json:"status"`
	Priority    string    `gorm:"default:medium" json:"priority"`
	AssignedTo  uint      `json:"assigned_to"`
	CreatedBy   uint      `json:"created_by"`
	DueDate     time.Time `json:"due_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Tags        []Tag     `gorm:"many2many:task_tags;" json:"tags"`
}

type Vote struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TaskID    uint      `gorm:"not null" json:"task_id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	VoteType  string    `gorm:"not null" json:"vote_type"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TaskID    uint      `gorm:"not null" json:"task_id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	Content   string    `gorm:"not null" json:"content"`
	CreatedAt time.Time `json:"created_at"`
	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type Tag struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `gorm:"unique;not null" json:"name"`
	Tasks []Task `gorm:"many2many:task_tags;" json:"tasks,omitempty"`
}

var db *gorm.DB

func parseUint(s string) uint {
	var result uint
	for _, c := range s {
		if c >= '0' && c <= '9' {
			result = result*10 + uint(c-'0')
		}
	}
	return result
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	InitJWTSecret()
	initDB()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api")
	{
		api.POST("/register", Register)
		api.POST("/login", Login)

		auth := api.Group("")
		auth.Use(AuthMiddleware())
		{
			auth.GET("/profile", GetProfile)
			auth.GET("/users", GetUsers)

			auth.GET("/tasks", GetTasks)
			auth.GET("/tasks/:id", GetTask)
			auth.POST("/tasks", CreateTask)
			auth.PUT("/tasks/:id", UpdateTask)
			auth.DELETE("/tasks/:id", DeleteTask)
			auth.PUT("/tasks/:id/complete", MarkTaskComplete)

			auth.POST("/tasks/:id/vote", VoteTask)
			auth.GET("/tasks/:id/votes", GetTaskVotes)

			auth.GET("/tasks/:id/comments", GetTaskComments)
			auth.POST("/tasks/:id/comments", CreateComment)
			auth.PUT("/comments/:id", UpdateComment)
			auth.DELETE("/comments/:id", DeleteComment)

			auth.GET("/tags", GetTags)
			auth.POST("/tags", CreateTag)
			auth.DELETE("/tags/:id", DeleteTag)

			auth.GET("/stats", GetStats)

			auth.PUT("/profile/password", ChangePassword)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8742"
	}

	log.Printf("Server starting on port %s...", port)
	r.Run(":" + port)
}

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("taskcoop.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	db.AutoMigrate(&User{}, &Task{}, &Vote{}, &Comment{}, &Tag{})
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization token required"})
			c.Abort()
			return
		}

		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		claims, err := ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}
