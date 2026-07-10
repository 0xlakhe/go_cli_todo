package task

import (
	"encoding/json"
	"fmt"
	"os"
)

type Storage interface{
	Save(tasks []Task) error
	Load()([]Task,error)
	
}

type FileStorage struct{
	path string
}

func NewFile(name string) *FileStorage{
	return &FileStorage{path: name}	
}

func (f *FileStorage) Save(tasks []Task) error{
	res,err:=json.MarshalIndent(tasks,"","  ")
	if  err!=nil{
		return fmt.Errorf("marshaling tasks: %w",err)
	}
	err=os.WriteFile(f.path,res,0644)
	if err!=nil{
		return fmt.Errorf("writing file: %w",err)
	}
	return nil
}

func(f *FileStorage) Load()([]Task,error){
	byteData,err:=os.ReadFile(f.path)
	var tasks []Task
	if err!=nil{
		return nil,fmt.Errorf("reading file: %w",err)
	}
	err=json.Unmarshal(byteData,&tasks)
	if err!=nil{
		return nil,fmt.Errorf("unmarshaling tasks: %w",err)
	}
	return tasks,nil
}