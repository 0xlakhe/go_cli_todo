package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"taskmanager/task"
	"time"
)

func main(){
	storage:=task.NewFile("tasks.json")
	tasks:= &task.TaskList{}
	loaded,err:=storage.Load()
	if err!=nil{
		if !errors.Is(err,fs.ErrNotExist){
			fmt.Println("warning: could not load tasks:",err)
		}
	}else{
		tasks.Load(loaded)
	}

	server:=Server{tasks: tasks,storage: storage}
	mux:=http.NewServeMux()
	mux.HandleFunc("GET /tasks",server.listTaskHandler)
	mux.HandleFunc("POST /tasks/create",server.createTaskHandler)
	mux.HandleFunc("POST /tasks/{id}/complete",server.completeTaskHandler)
	mux.HandleFunc("DELETE /tasks/{id}",server.deleteTaskHandler)

	srv:=&http.Server{Addr: ":8080",Handler: mux}
	go func ()  {
		if err:=srv.ListenAndServe();err!=nil && err!=http.ErrServerClosed{
			fmt.Println("server error:",err)
		}
	}()
	stop:=make(chan os.Signal,1)
	signal.Notify(stop,os.Interrupt)
	<-stop
	fmt.Println("shutting down...")
	ctx,cancel:=context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}