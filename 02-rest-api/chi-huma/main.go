package main

import (
	"context"
	"net/http"
	"rest-api/storage"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
)

type CreateTaskInput struct {
	Body struct {
		Title string `json:"title" minLength:"3" doc:"ชื่องานที่ต้องทำ"`
	}
}

type CreateTaskOutput struct {
	Body struct {
		Message string       `json:"message"`
		Task    storage.Task `json:"task"`
	}
}

func main() {
	router := chi.NewMux()
	api := humachi.New(router, huma.DefaultConfig("Task API", "1.0.0"))

	// สังเกต Signature ของฟังก์ชัน: รับ input *CreateTaskInput และคืน (*CreateTaskOutput, error)
	// เหมือน FastAPI ที่รับ Pydantic Model และ return dict/Model เลย!
	huma.Post(api, "/tasks", func(ctx context.Context, input *CreateTaskInput) (*CreateTaskOutput, error) {
		task, err := storage.AppendTask(input.Body.Title, "chi-huma")
		if err != nil {
			return nil, huma.Error500InternalServerError("ไม่สามารถบันทึกข้อมูลได้", err)
		}
		resp := &CreateTaskOutput{}
		resp.Body.Message = "สร้างสำเร็จ"
		resp.Body.Task = task
		return resp, nil
	})

	http.ListenAndServe(":8080", router)
}