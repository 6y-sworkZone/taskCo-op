package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetTasks(c *gin.Context) {
	userID := c.GetUint("user_id")
	userRole := c.GetString("user_role")

	status := c.Query("status")
	priority := c.Query("priority")
	sortBy := c.Query("sort_by")
	assignedTo := c.Query("assigned_to")
	tagID := c.Query("tag_id")

	var tasks []Task
	query := db.Model(&Task{})

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}
	if assignedTo != "" {
		assignedToID, _ := strconv.Atoi(assignedTo)
		query = query.Where("assigned_to = ?", assignedToID)
	}
	if tagID != "" {
		query = query.Joins("JOIN task_tags ON tasks.id = task_tags.task_id").Where("task_tags.tag_id = ?", tagID)
	}

	if userRole != "admin" {
		query = query.Where("created_by = ? OR assigned_to = ?", userID, userID)
	}

	if sortBy == "due_date" {
		query = query.Order("due_date ASC")
	} else if sortBy == "priority" {
		query = query.Order("CASE priority WHEN 'high' THEN 1 WHEN 'medium' THEN 2 WHEN 'low' THEN 3 END")
	} else {
		query = query.Order("created_at DESC")
	}

	if err := query.Preload("Tags").Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func GetTask(c *gin.Context) {
	taskID := c.Param("id")

	var task Task
	if err := db.Preload("Tags").First(&task, taskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func CreateTask(c *gin.Context) {
	userID := c.GetUint("user_id")

	var input struct {
		Title       string    `json:"title" binding:"required"`
		Description string    `json:"description"`
		Priority    string    `json:"priority"`
		AssignedTo  uint      `json:"assigned_to"`
		DueDate     time.Time `json:"due_date"`
		TagIDs      []uint    `json:"tag_ids"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	priority := input.Priority
	if priority != "high" && priority != "medium" && priority != "low" {
		priority = "medium"
	}

	task := Task{
		Title:       input.Title,
		Description: input.Description,
		Priority:    priority,
		AssignedTo:  input.AssignedTo,
		CreatedBy:   userID,
		DueDate:     input.DueDate,
		Status:      "pending",
	}

	if err := db.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
		return
	}

	if len(input.TagIDs) > 0 {
		var tags []Tag
		db.Find(&tags, input.TagIDs)
		db.Model(&task).Association("Tags").Append(tags)
	}

	if err := db.Preload("Tags").First(&task, task.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load task"})
		return
	}

	c.JSON(http.StatusCreated, task)
}

func UpdateTask(c *gin.Context) {
	userID := c.GetUint("user_id")
	userRole := c.GetString("user_role")
	taskID := c.Param("id")

	var task Task
	if err := db.Preload("Tags").First(&task, taskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	if userRole != "admin" && task.CreatedBy != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to update this task"})
		return
	}

	if time.Now().After(task.DueDate) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot update task after due date"})
		return
	}

	var input struct {
		Title       string    `json:"title"`
		Description string    `json:"description"`
		Status      string    `json:"status"`
		Priority    string    `json:"priority"`
		AssignedTo  uint      `json:"assigned_to"`
		DueDate     time.Time `json:"due_date"`
		TagIDs      []uint    `json:"tag_ids"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Title != "" {
		task.Title = input.Title
	}
	if input.Description != "" {
		task.Description = input.Description
	}
	if input.Status != "" && (input.Status == "pending" || input.Status == "in_progress" || input.Status == "completed") {
		task.Status = input.Status
	}
	if input.Priority != "" && (input.Priority == "high" || input.Priority == "medium" || input.Priority == "low") {
		task.Priority = input.Priority
	}
	if input.AssignedTo != 0 {
		task.AssignedTo = input.AssignedTo
	}
	if !input.DueDate.IsZero() {
		task.DueDate = input.DueDate
	}

	task.UpdatedAt = time.Now()

	if err := db.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	if input.TagIDs != nil {
		db.Model(&task).Association("Tags").Clear()
		if len(input.TagIDs) > 0 {
			var tags []Tag
			db.Find(&tags, input.TagIDs)
			db.Model(&task).Association("Tags").Append(tags)
		}
	}

	if err := db.Preload("Tags").First(&task, task.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

func DeleteTask(c *gin.Context) {
	userID := c.GetUint("user_id")
	userRole := c.GetString("user_role")
	taskID := c.Param("id")

	var task Task
	if err := db.First(&task, taskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	if userRole != "admin" && task.CreatedBy != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to delete this task"})
		return
	}

	if err := db.Delete(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
		return
	}

	db.Where("task_id = ?", taskID).Delete(&Vote{})

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

func MarkTaskComplete(c *gin.Context) {
	userID := c.GetUint("user_id")
	userRole := c.GetString("user_role")
	taskID := c.Param("id")

	var task Task
	if err := db.First(&task, taskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	if userRole != "admin" && task.AssignedTo != userID && task.CreatedBy != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to complete this task"})
		return
	}

	if time.Now().After(task.DueDate) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot mark task as complete after due date"})
		return
	}

	task.Status = "completed"
	task.UpdatedAt = time.Now()

	if err := db.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark task as complete"})
		return
	}

	c.JSON(http.StatusOK, task)
}
