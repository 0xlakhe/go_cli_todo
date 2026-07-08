package task

import (
	"fmt"
	"testing"
)


func TestAdd(t *testing.T){
	t1:=TaskList{}
	task:=t1.Add("hello subu")

	if task.Title!="hello subu"{
		t.Errorf("expected title %q, got %q", "hello subu", task.Title)
	}
}


func TestComplete(t *testing.T){
	found:=false
	t1:=TaskList{}
	t1.Add("foryou")
	t1.Complete(1)

	tasks:=t1.tasks

	for _,t2:=range tasks{
		if t2.ID==1{
			if t2.Done!=true{
				t.Errorf("expected done to be %t, go %t",true,t2.Done)
			}
			found=true
		}
	}
	if !found{
		t.Errorf("id %d not found",t1.nextID)
	}
}

func TestDelete(t *testing.T){
	t1:=TaskList{}
	t1.Add("dinchak")
	t1.Delete(1)
	tasks:=t1.tasks

	for _,t2:=range tasks{
		if t2.ID==1{
			t.Errorf("expected %d to be deleted",t2.ID)
		}
	}
}

type MemoryStorage struct{
	storage []Task
}

func (m *MemoryStorage) Save(tasks []Task) error{
	m.storage = tasks
	return nil
}

func (m *MemoryStorage) Load()([]Task, error){
	return m.storage,nil
}

func TestStorage(t *testing.T){
	var store Storage= &MemoryStorage{storage: make([]Task, 0)}
	
	allTasks:=TaskList{}
	for i:=range 5{
		toAdd:=fmt.Sprintf("t%d",i)
		allTasks.Add(toAdd)
	}

	err:=store.Save(allTasks.tasks)
	if err!=nil{
		t.Errorf("save error: %q",err)
	}
	loadedTasks,err:= store.Load();
	if err!=nil{
		t.Errorf("load error: %q",err)
	}

	if len(allTasks.tasks)!=len(loadedTasks){
		t.Errorf("expected %d tasks, got %d",len(allTasks.tasks),len(loadedTasks))
	}
	for index,task:= range allTasks.tasks{
		if !loadedTasks[index].Equal(task){
			t.Errorf("expected %v to be same as %v",task,allTasks.tasks[index])
		}
	}
}

func (t Task) Equal(other Task) bool{
	if t.ID!=other.ID || t.Title!=other.Title || t.Done!=other.Done{
		return false
	}
	if !t.CreatedAt.Equal(other.CreatedAt){
		return false
	}
	return  true
}