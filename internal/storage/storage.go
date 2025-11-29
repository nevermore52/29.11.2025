package storage

import (
	"encoding/json"
	"link-checker/internal/models"
	"log"
	"os"
	"sync"
)

type Storage struct {
	linkLists	map[int]*models.LinkList
	fileName	string
	mu			sync.RWMutex
}

func NewStorage(fileName string) *Storage {
	s := &Storage{
		linkLists: make(map[int]*models.LinkList),
		fileName:  fileName,
	}

	go s.loadJson()
	return s
}

func (s *Storage) loadJson() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(s.fileName) 
	if err != nil {
		log.Println("Ошибка при чтении json файла.", err)
		return
	}  
	
	var linkLists []*models.LinkList
	json.Unmarshal(data, &linkLists)

	for _, linkList := range linkLists {
		s.linkLists[linkList.Id] = linkList
	}
}

func (s *Storage) saveJson() {
	s.mu.Lock()
	defer s.mu.Unlock()

	linkLists := make([]*models.LinkList, 0, len(s.linkLists))

	for _, linkList := range s.linkLists {
		linkLists = append(linkLists, linkList)
	}

	data, err := json.MarshalIndent(linkLists, " ", "	")
	if err != nil {
		return
	}
	os.WriteFile(s.fileName, data, 0644)
}

func (s *Storage) GetNextid() int {
	if len(s.linkLists) == 0 {
		return 1
	}

	lastID := 0
	for id := range s.linkLists {
		if id > lastID {
			lastID = id
		}
	}
	return lastID + 1
}

func (s *Storage) CreateList(links []string, result []models.CheckLinkResult) *models.LinkList {
	s.mu.Lock()
	defer s.mu.Unlock()

	list := &models.LinkList {
		Id: s.GetNextid(),
		Results: result,
	}

	s.linkLists[list.Id] = list

	go s.saveJson()
	return list
}

func (s *Storage) GetList(listId []int) []*models.LinkList{
	s.mu.RLock()
	defer s.mu.RUnlock()

	var Lists []*models.LinkList
	for id, list := range s.linkLists {
		for _, v := range listId {
			if id == v {
				Lists = append(Lists, list)
			}
		}
	}
	
	return Lists
}