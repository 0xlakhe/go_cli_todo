package task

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