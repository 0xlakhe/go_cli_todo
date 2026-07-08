package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"taskmanager/task"
)


func main(){
	scanner:=bufio.NewReader(os.Stdin)
	tasks:=task.TaskList{}
	var location task.Storage=task.NewFile("tasks.json")
	toLoad,err:=location.Load()
	if err!=nil{
		if errors.Is(err,fs.ErrNotExist){
			fmt.Println("File doesn't  exists, creating new file")
		}else{
			fmt.Println(err)
		}
	}
	tasks.Load(toLoad)

	fmt.Println("Welcome to Task Manager.")
	for {
		fmt.Println("Please Choose:\n1. Add task\n2. List tasks\n3. Complete Task\n4. Delete Task \n5. Quit ")
		inputStr,_:=scanner.ReadString('\n');
		num,err:=strconv.Atoi(strings.TrimSpace(inputStr))
		if err!=nil{
			fmt.Println("Error: That was not a valid number!")
			continue
		}
		switch num{
		case 1:
			fmt.Println("Enter the title of the task.")
			title,_:=scanner.ReadString('\n');
			res:=tasks.Add(strings.TrimSpace(title))
			ans,err:=json.MarshalIndent(res,"","  ")
			if err!=nil{
				fmt.Printf("Error occurred, %s",err)
				continue
			}
			fmt.Println(string(ans))
		case 2:
			fmt.Println("Here is every task in the list")
			allTasks:=tasks.Tasks()
			t,_:=json.MarshalIndent(allTasks,"","  ")
			fmt.Println(string(t))
		case 3:
			fmt.Println("Enter the id you want to toggle Complete")
			inputStr,_:=scanner.ReadString('\n')
			id,err:=strconv.Atoi(strings.TrimSpace(inputStr))
			if err!=nil{
				fmt.Println(err)
				continue
			}
			err=tasks.Complete(id);
			if err!=nil{
				fmt.Println(err)
				continue	
			}
			fmt.Printf("Task %d updated Done to True\n",id)

		case 4:
			fmt.Println("Enter the task id you want to delete")
			inputStr,_:=scanner.ReadString('\n')
			id,err:=strconv.Atoi(strings.TrimSpace(inputStr))
			if err!=nil{
				fmt.Println(err)
				continue
			}
			err=tasks.Delete(id);
			if err!=nil{
				fmt.Println(err);
				continue
			}
			fmt.Printf("Task %d deleted successfully\n",id)
		case 5:
			err:=location.Save(tasks.Tasks())
			if err!=nil{
				fmt.Println(err)
				return
			}
			fmt.Printf("saved to file",)
			return
		}
	}
}