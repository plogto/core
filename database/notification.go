package database

import (
	"github.com/imattrose/plog-core/graph/model"
	"github.com/go-pg/pg"
)

type Notification struct {
	DB *pg.DB
}

func (n *Notification) CreateNotification(notification *model.Notification) (*model.Notification, error) {
	_, err := n.DB.Model(notification).Returning("*").Insert()
	return notification, err
}
