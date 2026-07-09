package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"taskmanager/task"
)

type Server struct{
	tasks task.TaskList
}

func (s *Server) listTaskHandler(w http.ResponseWriter, r *http.Request){
	allTasks:=s.tasks.Tasks()
	data,err:=json.MarshalIndent(allTasks,"","  ")
	if err!=nil{
		http.Error(w, "failed to encode tasks", http.StatusInternalServerError)
		return
	}
	w.Write(data)
}

type CreateTaskRequest struct{
	Title string `json:"title"`
}

func (s *Server) createTaskHandler(w http.ResponseWriter, r  *http.Request){
	if r.Method!=http.MethodPost{
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req CreateTaskRequest
	err:=json.NewDecoder(r.Body).Decode(&req)
	if err!=nil{
		http.Error(w,"invalid json", http.StatusBadRequest)
		return
	}
	if len(strings.TrimSpace(req.Title))==0{
		http.Error(w,"title cannot be empty",http.StatusBadRequest)
		return
	}
	res:=s.tasks.Add(req.Title)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

func (s *Server) completeTaskHandler(w http.ResponseWriter, r *http.Request){
	idStr:=r.PathValue("id")
	id,err:=strconv.Atoi(idStr)
	if err!=nil{
		http.Error(w,"not a valid number",http.StatusBadRequest)
		return
	}
	err=s.tasks.Complete(id)
	if err!=nil{
		http.Error(w,err.Error(),http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode("updated successfully")
}

func (s *Server) deleteTaskHandler(w http.ResponseWriter, r *http.Request){
	idStr:=r.PathValue("id")
	id,err:=strconv.Atoi(idStr)
	if err!=nil{
		http.Error(w,"not a valid number", http.StatusBadRequest)
		return
	}
	err=s.tasks.Delete(id)
	if err!=nil{
		http.Error(w,err.Error(),http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode("deleted successfully")
}

func main(){
	server:=&Server{tasks:task.TaskList{}}
	server.tasks.Add("i")
	server.tasks.Add("am")
	server.tasks.Add("sad")
	mux:=http.NewServeMux()
	mux.HandleFunc("GET /tasks",server.listTaskHandler)
	mux.HandleFunc("POST /tasks/create",server.createTaskHandler)
	mux.HandleFunc("POST /tasks/{id}/complete",server.completeTaskHandler)
	mux.HandleFunc("DELETE /tasks/{id}",server.deleteTaskHandler)
	http.ListenAndServe(":8080",mux)
}