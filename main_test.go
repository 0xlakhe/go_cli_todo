package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"taskmanager/task"
	"testing"
)

func TestListTaskHandler(t *testing.T){
	tasks:=&task.TaskList{}
	tasks.Add("test task")
	server:=Server{tasks:tasks,storage: &task.MemoryStorage{}}
	req:=httptest.NewRequest(http.MethodGet,"/tasks",nil)
	rec:=httptest.NewRecorder()

	server.listTaskHandler(rec,req)

	var returnedTasks []task.Task
	if err:=json.NewDecoder(rec.Body).Decode(&returnedTasks);err!=nil{
		t.Errorf("failed to decode response body: %v", err)
	}

	if rec.Code!=http.StatusOK{
		t.Errorf("expected status %d, got %d",http.StatusOK,rec.Code)
	}
}

func TestCreateTaskHandler(t *testing.T){
	tasks:=&task.TaskList{}
	jsonBody:=strings.NewReader(`{"title":"subu"}`)
	server:=Server{tasks:tasks,storage: &task.MemoryStorage{}}
	req:=httptest.NewRequest(http.MethodPost,"/tasks/create",jsonBody)
	rec:=httptest.NewRecorder()

	server.createTaskHandler(rec,req)
	if rec.Code!=http.StatusCreated{
		t.Errorf("expected status %d, got %d",http.StatusCreated,rec.Code)
	}

	allTasks:=tasks.Tasks()
	if len(allTasks)==0 || allTasks[0].Title!="subu"{
		t.Errorf("failed to create task")
	}
}

func TestListTaskHandlerEmpty(t *testing.T){
	tasks:=&task.TaskList{}
	server:=Server{tasks:tasks,storage:&task.MemoryStorage{} }

	req:=httptest.NewRequest(http.MethodGet,"/tasks",nil)
	rec:=httptest.NewRecorder()

	server.listTaskHandler(rec,req)
	if rec.Code!=http.StatusOK{
		t.Errorf("expected status %d, got %d",http.StatusOK,rec.Code)
	}
	bodyStr:=strings.TrimSpace(rec.Body.String())

	if bodyStr!="[]"{
		t.Errorf("expected empty Json array '[]', got raw response string: %q",bodyStr)
	}
}