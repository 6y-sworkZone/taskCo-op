package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type VoteStats struct {
	TotalVotes int            `json:"total_votes"`
	Breakdown  map[string]int `json:"breakdown"`
	Percent    map[string]float64 `json:"percent"`
	UserVoted  string         `json:"user_voted,omitempty"`
}

func VoteTask(c *gin.Context) {
	userID := c.GetUint("user_id")
	taskID := c.Param("id")

	var task Task
	if err := db.First(&task, taskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	if time.Now().After(task.DueDate) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot vote after due date"})
		return
	}

	var input struct {
		VoteType string `json:"vote_type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.VoteType != "up" && input.VoteType != "down" && input.VoteType != "neutral" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid vote type"})
		return
	}

	var existingVote Vote
	result := db.Where("task_id = ? AND user_id = ?", taskID, userID).First(&existingVote)

	if result.Error == nil {
		existingVote.VoteType = input.VoteType
		if err := db.Save(&existingVote).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update vote"})
			return
		}
		c.JSON(http.StatusOK, existingVote)
	} else {
		vote := Vote{
			TaskID:   task.ID,
			UserID:   userID,
			VoteType: input.VoteType,
		}

		if err := db.Create(&vote).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create vote"})
			return
		}
		c.JSON(http.StatusCreated, vote)
	}
}

func GetTaskVotes(c *gin.Context) {
	userID := c.GetUint("user_id")
	taskID := c.Param("id")

	var votes []Vote
	if err := db.Where("task_id = ?", taskID).Find(&votes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch votes"})
		return
	}

	breakdown := make(map[string]int)
	breakdown["up"] = 0
	breakdown["down"] = 0
	breakdown["neutral"] = 0

	for _, vote := range votes {
		breakdown[vote.VoteType]++
	}

	total := len(votes)
	percent := make(map[string]float64)
	if total > 0 {
		percent["up"] = float64(breakdown["up"]) / float64(total) * 100
		percent["down"] = float64(breakdown["down"]) / float64(total) * 100
		percent["neutral"] = float64(breakdown["neutral"]) / float64(total) * 100
	}

	userVoted := ""
	for _, vote := range votes {
		if vote.UserID == userID {
			userVoted = vote.VoteType
			break
		}
	}

	stats := VoteStats{
		TotalVotes: total,
		Breakdown:  breakdown,
		Percent:    percent,
		UserVoted:  userVoted,
	}

	c.JSON(http.StatusOK, stats)
}
