package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetStats(c *gin.Context) {
	userID := c.GetUint("user_id")
	userRole := c.GetString("user_role")

	var totalTasks int64
	var completedTasks int64
	var inProgressTasks int64
	var pendingTasks int64
	var totalVotes int64
	var userVoted int64

	baseTaskQuery := func() *gorm.DB {
		q := db.Model(&Task{})
		if userRole != "admin" {
			q = q.Where("created_by = ? OR assigned_to = ?", userID, userID)
		}
		return q
	}

	baseTaskQuery().Count(&totalTasks)
	baseTaskQuery().Where("status = ?", "completed").Count(&completedTasks)
	baseTaskQuery().Where("status = ?", "in_progress").Count(&inProgressTasks)
	baseTaskQuery().Where("status = ?", "pending").Count(&pendingTasks)

	voteQuery := db.Model(&Vote{})
	if userRole != "admin" {
		var taskIDs []uint
		db.Model(&Task{}).Select("id").Where("created_by = ? OR assigned_to = ?", userID, userID).Pluck("id", &taskIDs)
		if len(taskIDs) > 0 {
			voteQuery = voteQuery.Where("task_id IN ?", taskIDs)
		}
	}
	voteQuery.Count(&totalVotes)

	db.Model(&Vote{}).Where("user_id = ?", userID).Count(&userVoted)

	voteParticipation := 0.0
	if totalTasks > 0 {
		voteParticipation = float64(userVoted) / float64(totalTasks) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"total_tasks":         totalTasks,
		"completed_tasks":     completedTasks,
		"in_progress_tasks":   inProgressTasks,
		"pending_tasks":       pendingTasks,
		"total_votes":         totalVotes,
		"user_voted_count":    userVoted,
		"vote_participation":  voteParticipation,
	})
}
