package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

import (
	"sync"
)

type Resolver struct {
	users []*User
	mu    sync.Mutex
	nextID int
}

// NewResolver 新しいリゾルバーを作成
func NewResolver() *Resolver {
	return &Resolver{
		users: []*User{
			{ID: "1", Name: "山田太郎", Email: "yamada@example.com", Age: 30},
			{ID: "2", Name: "佐藤花子", Email: "sato@example.com", Age: 25},
			{ID: "3", Name: "鈴木一郎", Email: "suzuki@example.com", Age: 35},
		},
		nextID: 4,
	}
}
