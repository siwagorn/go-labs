package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// 1. Struct + JSON Tags (เทียบเท่า Pydantic Model ใน FastAPI)
// สังเกต: ชื่อฟิลด์ต้องขึ้นต้นด้วยตัวใหญ่ ไม่งั้น package json จะมองไม่เห็น!
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

const fileName = "tasks.json"

// 2. ฟังก์ชันอ่านไฟล์ (สังเกตการคืนค่า 2 ตัว: ข้อมูล และ error)
func loadTasks() ([]Task, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		// ถ้ายังไม่มีไฟล์ ให้คืนค่า Slice ว่างๆ โดยไม่ถือว่าเป็น Error ร้ายแรง
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}

	var tasks []Task
	// แปลง JSON bytes กลับเป็น Go Struct (ต้องส่ง &tasks คือ Pointer/Address ของตัวแปรเข้าไปให้ฟังก์ชันแก้ไขค่า)
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

// 3. ฟังก์ชันบันทึกไฟล์
func saveTasks(tasks []Task) error {
	// แปลง Struct เป็น JSON แบบจัดย่อหน้าสวยงาม (Indent)
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fileName, data, 0644)
}

func closeTasks(tasks []Task,id int) bool {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			return true
		}
	}
	return false
} 

func main() {
	// โหลดข้อมูลเก่า
	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	if len(os.Args) >= 3 && os.Args[1] == "done"{
		id, err := strconv.Atoi(os.Args[2])

		if err != nil{
			fmt.Println("Please use int or number for ID")
			return
		}
		if !closeTasks(tasks,id) {
			fmt.Println("Not Found Task ID : ",id)
			return
		}
	}else{
		
		// เพิ่ม Task ใหม่ (คล้าย tasks.push() ใน JS หรือ tasks.append() ใน Python)
		newTask := Task{
			ID:    len(tasks) + 1,
			Title: "เรียน Go พื้นฐานให้เข้าใจ",
			Done:  false,
		}
		tasks = append(tasks, newTask)
	}

	// บันทึกลงไฟล์
	if err := saveTasks(tasks); err != nil {
		fmt.Println("Error saving tasks:", err)
		return
	}

	// แสดงผลทั้งหมด (คล้าย for...of ใน JS)
	fmt.Println("รายการงานทั้งหมด:")
	for _, t := range tasks {
		fmt.Printf("[%d] %s (เสร็จแล้ว: %v)\n", t.ID, t.Title, t.Done)
	}
}