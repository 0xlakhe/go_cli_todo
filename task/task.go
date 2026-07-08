package task

import (
	"fmt"
	"time"
)

type Task struct{
	ID int `json:"id"`
	Title string `json:"title"`
	Done bool `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type TaskList struct{
	tasks []Task 
	nextID int
}

func (t *TaskList) Load(task []Task){
	t.tasks = task;
}

func (t *TaskList) Add(title string) Task{
	t.nextID+=1;
	task_to_add:=Task{ID: t.nextID, Title: title, Done: false,CreatedAt: time.Now()}
	t.tasks = append(t.tasks, task_to_add)
	return task_to_add
}

func(t *TaskList) Tasks() []Task{
	return t.tasks;
}

func(t *TaskList) Complete(id int)error{
	for i:=range t.tasks{
		if t.tasks[i].ID==id{
			t.tasks[i].Done=true
			return nil
		}
	}
	return fmt.Errorf("id: %d not found",id)
}

func (t *TaskList) Delete(id int) error{
	for i,task:=range t.tasks{
			if task.ID==id{
			t.tasks=append(t.tasks[:i],t.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("id: %d not found",id)
}

