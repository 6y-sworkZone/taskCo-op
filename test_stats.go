package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	// 1. 注册用户
	registerData := map[string]string{
		"username": "testuser",
		"password": "testpass",
		"role":     "admin",
	}
	jsonData, _ := json.Marshal(registerData)
	http.Post("http://localhost:8742/api/register", "application/json", bytes.NewBuffer(jsonData))

	// 2. 登录获取 token
	loginResp, _ := http.Post("http://localhost:8742/api/login", "application/json", bytes.NewBuffer(jsonData))
	var loginResult map[string]interface{}
	json.NewDecoder(loginResp.Body).Decode(&loginResult)
	token := loginResult["token"].(string)
	fmt.Println("Token:", token)

	// 3. 创建几个不同状态的任务
	statuses := []string{"pending", "in_progress", "completed", "pending", "in_progress"}
	for i, status := range statuses {
		taskData := map[string]interface{}{
			"title":       fmt.Sprintf("测试任务 %d", i+1),
			"description": fmt.Sprintf("状态: %s", status),
			"status":      status,
			"assigned_to": 1,
		}
		jsonTask, _ := json.Marshal(taskData)
		req, _ := http.NewRequest("POST", "http://localhost:8742/api/tasks", bytes.NewBuffer(jsonTask))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		http.DefaultClient.Do(req)
	}

	// 4. 测试统计接口
	req, _ := http.NewRequest("GET", "http://localhost:8742/api/stats", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	statsResp, _ := http.DefaultClient.Do(req)

	var statsResult map[string]interface{}
	json.NewDecoder(statsResp.Body).Decode(&statsResult)
	fmt.Println("\n=== 统计接口测试结果 ===")
	fmt.Printf("总任务数: %.0f\n", statsResult["total_tasks"].(float64))
	fmt.Printf("已完成: %.0f\n", statsResult["completed_tasks"].(float64))
	fmt.Printf("进行中: %.0f\n", statsResult["in_progress_tasks"].(float64))
	fmt.Printf("待处理: %.0f\n", statsResult["pending_tasks"].(float64))

	// 验证结果
	total := statsResult["total_tasks"].(float64)
	completed := statsResult["completed_tasks"].(float64)
	inProgress := statsResult["in_progress_tasks"].(float64)
	pending := statsResult["pending_tasks"].(float64)

	if total > 0 && completed > 0 && inProgress > 0 && pending > 0 {
		fmt.Println("\n✅ 修复成功！所有状态计数都大于0")
	} else {
		fmt.Println("\n❌ 修复失败！有状态计数为0")
	}
}
